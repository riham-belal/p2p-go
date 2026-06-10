package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

//  pair (client + serveur + ui)
//  TCP  :monPort  (échange de fichiers P2P)
//  HTTP :monPort+1 (interface web du pair)

const INDEX_ADDR = "localhost:9000"

var monPort string
var monDossier string
var httpPort string

// serveur TCP P2P
func demarrerServeurTCP() {
	ln, err := net.Listen("tcp", ":"+monPort)
	if err != nil {
		log.Fatal("[TCP] Port", monPort, ":", err)
	}
	fmt.Printf("[TCP] Écoute P2P sur :%s\n", monPort)
	for {
		conn, err := ln.Accept()
		if err != nil {
			continue
		}
		go gererRequeteFichier(conn)
	}
}

func gererRequeteFichier(conn net.Conn) {
	defer conn.Close()
	buf := make([]byte, 1024)
	n, err := conn.Read(buf)
	if err != nil {
		return
	}
	msg := strings.TrimSpace(string(buf[:n]))
	parts := strings.SplitN(msg, ";", 2)
	if len(parts) != 2 || strings.ToUpper(parts[0]) != "GET" {
		conn.Write([]byte("ERREUR: format GET;fichier"))
		return
	}
	nom := strings.TrimSpace(parts[1])
	chemin := filepath.Join(monDossier, nom)
	f, err := os.Open(chemin)
	if err != nil {
		conn.Write([]byte("ERREUR: fichier introuvable"))
		return
	}
	defer f.Close()
	fmt.Printf("[TCP] Envoi '%s' → %s\n", nom, conn.RemoteAddr())
	conn.Write([]byte("FILENAME;" + nom + "\n"))
	io.Copy(conn, f)
}

// communication avec l'index
func sEnregistrer() string {
	conn, err := net.Dial("tcp", INDEX_ADDR)
	if err != nil {
		return "Erreur: impossible de joindre l'index"
	}
	defer conn.Close()
	myIP := conn.LocalAddr().(*net.TCPAddr).IP.String()
	files := listerFichiers()
	msg := fmt.Sprintf("REGISTER;%s:%s;%s", myIP, monPort, strings.Join(files, ","))
	conn.Write([]byte(msg))
	buf := make([]byte, 512)
	n, _ := conn.Read(buf)
	return string(buf[:n])
}

func chercherFichier(nom string) []string {
	conn, err := net.Dial("tcp", INDEX_ADDR)
	if err != nil {
		return nil
	}
	defer conn.Close()
	conn.Write([]byte("SEARCH;" + nom))
	buf := make([]byte, 4096)
	n, _ := conn.Read(buf)
	rep := string(buf[:n])
	if strings.HasPrefix(rep, "FOUND:") {
		return strings.Split(strings.TrimPrefix(rep, "FOUND:"), ",")
	}
	return nil
}

func telechargerDepuis(adresse, nom string) (string, error) {
	conn, err := net.Dial("tcp", adresse)
	if err != nil {
		return "", fmt.Errorf("connexion impossible: %v", err)
	}
	defer conn.Close()
	conn.Write([]byte("GET;" + nom))
	reader := bufio.NewReader(conn)
	firstLine, err := reader.ReadString('\n')
	if err != nil {
		return "", err
	}
	firstLine = strings.TrimSpace(firstLine)
	if strings.HasPrefix(firstLine, "ERREUR") {
		return "", fmt.Errorf(firstLine)
	}
	parts := strings.SplitN(firstLine, ";", 2)
	if len(parts) != 2 {
		return "", fmt.Errorf("protocole invalide")
	}
	dest := filepath.Join(monDossier, "dl_"+parts[1])
	f, err := os.Create(dest)
	if err != nil {
		return "", err
	}
	defer f.Close()
	n, _ := io.Copy(f, reader)
	return fmt.Sprintf("Fichier '%s' reçu (%d octets)", parts[1], n), nil
}

func listerFichiers() []string {
	var list []string
	entries, err := os.ReadDir(monDossier)
	if err != nil {
		return list
	}
	for _, e := range entries {
		if !e.IsDir() && !strings.HasPrefix(e.Name(), "dl_") {
			list = append(list, e.Name())
		}
	}
	return list
}

// API HTTP du pair
func cors(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET,POST,OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == "OPTIONS" {
			w.WriteHeader(204)
			return
		}
		next(w, r)
	}
}

// GET /api/info
func apiInfo(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"port":     monPort,
		"dossier":  monDossier,
		"fichiers": listerFichiers(),
	})
}

// POST /api/register
func apiRegister(w http.ResponseWriter, r *http.Request) {
	resp := sEnregistrer()
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"result": resp})
}

// GET /api/search?fichier=xxx
func apiSearch(w http.ResponseWriter, r *http.Request) {
	nom := r.URL.Query().Get("fichier")
	ips := chercherFichier(nom)
	w.Header().Set("Content-Type", "application/json")
	if ips == nil {
		ips = []string{}
	}
	json.NewEncoder(w).Encode(map[string]interface{}{"fichier": nom, "pairs": ips})
}

// POST /api/download  body: {"adresse":"ip:port","fichier":"xxx"}
func apiDownload(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Adresse string `json:"adresse"`
		Fichier string `json:"fichier"`
	}
	json.NewDecoder(r.Body).Decode(&body)
	msg, err := telechargerDepuis(body.Adresse, body.Fichier)
	w.Header().Set("Content-Type", "application/json")
	if err != nil {
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}
	json.NewEncoder(w).Encode(map[string]string{"result": msg})
}

func startHTTP() {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/info", cors(apiInfo))
	mux.HandleFunc("/api/register", cors(apiRegister))
	mux.HandleFunc("/api/search", cors(apiSearch))
	mux.HandleFunc("/api/download", cors(apiDownload))
	mux.Handle("/", http.FileServer(http.Dir("./static")))
	fmt.Printf("[HTTP] Interface web sur http://localhost:%s\n", httpPort)
	log.Fatal(http.ListenAndServe(":"+httpPort, mux))
}

func main() {
	reader := bufio.NewReader(os.Stdin)

	fmt.Print("Port TCP P2P (ex: 8001): ")
	monPort, _ = reader.ReadString('\n')
	monPort = strings.TrimSpace(monPort)

	fmt.Print("Dossier de partage (ex: ./fichiers): ")
	monDossier, _ = reader.ReadString('\n')
	monDossier = strings.TrimSpace(monDossier)

	// port HTTP = Port TCP + 100
	p := 0
	fmt.Sscanf(monPort, "%d", &p)
	httpPort = fmt.Sprintf("%d", p+100)

	os.MkdirAll(monDossier, 0755)

	go demarrerServeurTCP()

	fmt.Println("\n[INFO] Enregistrement...")
	fmt.Println(sEnregistrer())

	startHTTP()
}
