# P2P-Go  
### Hybrid Peer-to-Peer File Sharing System in Go

P2P-Go is a hybrid peer-to-peer file sharing platform built in Go, inspired by Napster’s architecture. It demonstrates concurrent distributed communication through a centralized indexing server (super-peer) and direct peer-to-peer file transfers.

The project leverages:

- **Go goroutines & channels** for concurrency
- **SQLite** for persistent peer indexing
- **TCP sockets** for inter-peer communication
- **RESTful HTTP APIs**
- **Real-time web interfaces** for monitoring and interaction

---

# Features

- Hybrid **P2P architecture**
- Centralized file indexing
- Direct peer-to-peer file transfer
- Concurrent processing with goroutines
- Persistent peer registry with SQLite
- Web-based monitoring dashboards
- Real-time peer updates
- Multi-peer scalability

---

# Architecture

```text
┌─────────────────────────────────────────────┐
│          Super-Peer (Index Server)          │
│                                             │
│  TCP :9000   ←→ Registration / Search       │
│  HTTP :9001  ←→ Web Dashboard               │
│  SQLite      ←→ Peer Database               │
└──────────────┬──────────────────────────────┘
               │
        REGISTER / SEARCH
               │
       ┌───────┴────────┐
       │                │
┌──────▼──────┐   ┌─────▼───────┐
│   Peer A    │   │   Peer B    │   ...
│ TCP  :8001  │   │ TCP  :8002  │
│ HTTP :8101  │   │ HTTP :8102  │
│ ./files     │   │ ./files2    │
└──────┬──────┘   └─────┬───────┘
       │                │
       └──── GET ───────┘
      (Direct File Transfer)
```

---

# System Workflow

## File Search Process

1. **Peer B** sends:

```text
SEARCH;file.txt
```

to the super-peer.

2. The super-peer responds:

```text
FOUND:127.0.0.1:8001
```

3. Peer B directly contacts Peer A:

```text
GET;file.txt
```

4. Peer A sends the file

5. The file is downloaded to:

```text
./files2/dl_file.txt
```

---

# Tech Stack

- **Go 1.21+**
- **SQLite**
- **TCP Sockets**
- **HTTP / REST**
- **HTML / CSS / JavaScript**
- **Goroutines & Channels**

---

# Why a Super-Peer Architecture?

This project uses a **hybrid P2P model** to combine the advantages of centralized and decentralized systems.

### Advantages

- Faster file discovery
- Simplified indexing
- Efficient peer lookup
- Reduced search overhead
- Easier monitoring and management

This architecture is ideal for demonstrating distributed systems concepts while remaining practical to implement.

---

# Prerequisites

Install:

- Go 1.21+
- GCC (required for SQLite driver)

### Ubuntu / Debian

```bash
sudo apt update
sudo apt install golang gcc
```

---

# Installation

Clone the repository:

```bash
git clone https://github.com/YOUR_USERNAME/p2p-go.git
cd p2p-go
```

---

## Super-Peer Setup

```bash
cd super-peer
go mod init super-peer
go get github.com/mattn/go-sqlite3
```

---

## Peer Setup

```bash
cd ../peer
go mod init peer
```

---

# Running the Project

## Terminal 1 — Start the Super-Peer

```bash
cd super-peer
go run main.go
```

Dashboard:

```text
http://localhost:9001
```

---

## Terminal 2 — Start Peer A

```bash
cd peer
go run main.go
```

Configuration:

- TCP Port: **8001**
- Shared Folder: **./files**

Dashboard:

```text
http://localhost:8101
```

---

## Terminal 3 — Start Peer B

```bash
cd peer
go run main.go
```

Configuration:

- TCP Port: **8002**
- Shared Folder: **./files2**

Dashboard:

```text
http://localhost:8102
```

---

You can launch as many peers as needed by assigning unique ports.

---

# Usage

## Sharing a File

Create a file inside Peer A’s shared folder:

```bash
echo "Hello from Peer A" > peer/files/example.txt
```

Then click:

**⊕ Re-register**

in the peer web interface.

---

## Searching for a File

1. Open Peer B dashboard

```text
http://localhost:8102
```

2. Enter:

```text
example.txt
```

3. Click **Search**

---

## Downloading a File

Click:

**⬇ Download**

The downloaded file will appear as:

```text
dl_example.txt
```

---

# TCP Protocol Specification

| Operation | Request Format | Response |
|-----------|---------------|----------|
| Register Peer | `REGISTER;ip:port;file1,file2` | `OK:registered` |
| Search File | `SEARCH;filename` | `FOUND:ip:port` / `NOT_FOUND` |
| Download File | `GET;filename` | `FILENAME;name\n` + raw bytes |

---

# Implemented Distributed Systems Concepts

## Concurrency

- Goroutines
- Channels
- Non-blocking operations

---

## Networking

- TCP socket communication
- Direct peer-to-peer transfer
- Message-based protocol

---

## Persistence

- SQLite database
- Peer metadata storage
- File indexing

---

## Web Integration

- REST API endpoints
- Live dashboards
- Auto-refresh monitoring

---
