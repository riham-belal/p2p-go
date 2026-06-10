package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"net/http"
	"strings"

	_ "github.com/mattn/go-sqlite3"
)

//  super pair (index p2p)
//  TCP :9000  (protocole texte pour les pairs)
//  HTTP :9001 (API JSON pour l'interface web)

var db *sql.DB

type RegisterRequest struct {
	IP       string
	Fichiers string
	RespCh   chan string
}
type SearchRequest struct {
	Fichier string
	RespCh  chan string
}

var registerCh = make(chan RegisterRequest, 10)
var searchCh = make(chan SearchRequest, 10)

// microservice REGISTER
func serviceRegister() {
	for req := range registerCh {
		var existing string
		err := db.QueryRow("SELECT fichiers FROM pairs WHERE ip=?", req.IP).Scan(&existing)
		if err == sql.ErrNoRows {
			db.Exec("INSERT INTO pairs (ip,fichiers) VALUES (?,?)", req.IP, req.Fichiers)
			fmt.Printf("[REGISTER] +%s → %s\n", req.IP, req.Fichiers)
			req.RespCh <- "OK:enregistré"
		} else {
			db.Exec("UPDATE pairs SET fichiers=? WHERE ip=?", req.Fichiers, req.IP)
			fmt.Printf("[REGISTER] ↺%s → %s\n", req.IP, req.Fichiers)
			req.RespCh <- "OK:mis à jour"
		}
	}
}

// microservice SEARCH
func serviceSearch() {
	for req := range searchCh {
		rows, _ := db.Query("SELECT ip,fichiers FROM pairs")
		var found []string
		for rows.Next() {
			var ip, fichiers string
			rows.Scan(&ip, &fichiers)
			for _, f := range strings.Split(fichiers, ",") {
				if strings.TrimSpace(f) == req.Fichier {
					found = append(found, ip)
					break
				}
			}
		}
		rows.Close()
		if len(found) == 0 {
			fmt.Printf("[SEARCH] '%s' → NOT FOUND\n", req.Fichier)
			req.RespCh <- "NOT_FOUND"
		} else {
			result := strings.Join(found, ",")
			fmt.Printf("[SEARCH] '%s' → %s\n", req.Fichier, result)
			req.RespCh <- "FOUND:" + result
		}
	}
}

// serveur TCP :9000
func handleTCP(conn net.Conn) {
	defer conn.Close()
	buf := make([]byte, 4096)
	n, err := conn.Read(buf)
	if err != nil {
		return
	}
	msg := strings.TrimSpace(string(buf[:n]))
	parts := strings.SplitN(msg, ";", 3)
	cmd := strings.ToUpper(strings.TrimSpace(parts[0]))
	switch cmd {
	case "REGISTER":
		if len(parts) != 3 {
			conn.Write([]byte("ERREUR: REGISTER;ip;fichiers"))
			return
		}
		ch := make(chan string)
		registerCh <- RegisterRequest{strings.TrimSpace(parts[1]), strings.TrimSpace(parts[2]), ch}
		conn.Write([]byte(<-ch))
	case "SEARCH":
		if len(parts) != 2 {
			conn.Write([]byte("ERREUR: SEARCH;fichier"))
			return
		}
		ch := make(chan string)
		searchCh <- SearchRequest{strings.TrimSpace(parts[1]), ch}
		conn.Write([]byte(<-ch))
	default:
		conn.Write([]byte("ERREUR: commande inconnue"))
	}
}

func startTCP() {
	ln, err := net.Listen("tcp", ":9000")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("[TCP] Écoute sur :9000")
	for {
		conn, err := ln.Accept()
		if err != nil {
			continue
		}
		go handleTCP(conn)
	}
}

// API HTTP :9001

func corsMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET,POST,DELETE,OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == "OPTIONS" {
			w.WriteHeader(204)
			return
		}
		next(w, r)
	}
}

// GET /api/pairs (liste tous les pairs)
func apiListPairs(w http.ResponseWriter, r *http.Request) {
	type Pair struct {
		ID       int    `json:"id"`
		IP       string `json:"ip"`
		Fichiers string `json:"fichiers"`
	}
	rows, err := db.Query("SELECT id,ip,fichiers FROM pairs ORDER BY id DESC")
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	defer rows.Close()
	var pairs []Pair
	for rows.Next() {
		var p Pair
		rows.Scan(&p.ID, &p.IP, &p.Fichiers)
		pairs = append(pairs, p)
	}
	if pairs == nil {
		pairs = []Pair{}
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(pairs)
}

// POST /api/register  body: {"ip":"...","fichiers":"..."}
func apiRegister(w http.ResponseWriter, r *http.Request) {
	var body struct {
		IP       string `json:"ip"`
		Fichiers string `json:"fichiers"`
	}
	json.NewDecoder(r.Body).Decode(&body)
	ch := make(chan string)
	registerCh <- RegisterRequest{body.IP, body.Fichiers, ch}
	resp := <-ch
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"result": resp})
}

// GET /api/search?fichier=xxx
func apiSearch(w http.ResponseWriter, r *http.Request) {
	fichier := r.URL.Query().Get("fichier")
	if fichier == "" {
		http.Error(w, "paramètre fichier manquant", 400)
		return
	}
	ch := make(chan string)
	searchCh <- SearchRequest{fichier, ch}
	resp := <-ch
	w.Header().Set("Content-Type", "application/json")
	var ips []string
	if strings.HasPrefix(resp, "FOUND:") {
		ips = strings.Split(strings.TrimPrefix(resp, "FOUND:"), ",")
	} else {
		ips = []string{}
	}
	json.NewEncoder(w).Encode(map[string]interface{}{"fichier": fichier, "pairs": ips})
}

// DELETE /api/pairs/:ip
func apiDeletePair(w http.ResponseWriter, r *http.Request) {
	ip := strings.TrimPrefix(r.URL.Path, "/api/pairs/")
	db.Exec("DELETE FROM pairs WHERE ip=?", ip)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"result": "supprimé"})
}

func startHTTP() {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/pairs", corsMiddleware(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "POST" {
			apiRegister(w, r)
		} else {
			apiListPairs(w, r)
		}
	}))
	mux.HandleFunc("/api/search", corsMiddleware(apiSearch))
	mux.HandleFunc("/api/pairs/", corsMiddleware(apiDeletePair))
	// servir le frontend statique
	mux.Handle("/", http.FileServer(http.Dir("./static")))
	fmt.Println("[HTTP] Interface web sur http://localhost:9001")
	log.Fatal(http.ListenAndServe(":9001", mux))
}

// main
func main() {
	var err error
	db, err = sql.Open("sqlite3", "./index.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	db.Exec(`CREATE TABLE IF NOT EXISTS pairs (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		ip TEXT UNIQUE,
		fichiers TEXT
	)`)
	go serviceRegister()
	go serviceSearch()
	go startTCP()
	startHTTP()
}
