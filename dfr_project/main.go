package main

import (
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/fsnotify/fsnotify"
)

const (
	port    = "8080"
	syncDir = "./sync_dir"
	logFile = "history.log"
)

var recentlyReceived = make(map[string]time.Time)

func main() {
	if len(os.Args) < 2 {
		log.Fatal("Usage: go run . <IP_DE_L_AUTRE_MACHINE>")
	}
	remoteIP := os.Args[1]

	os.MkdirAll(syncDir, 0755)
	logAction("SYSTEM", "Démarrage du service DFR")

	go startServer()
	startWatcher(remoteIP)
}

// --- SYSTÈME DE LOG ---
func logAction(action, message string) {
	f, err := os.OpenFile(logFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		fmt.Println("Erreur log:", err)
		return
	}
	defer f.Close()

	timestamp := time.Now().Format("2006-01-02 15:04:05")
	logLine := fmt.Sprintf("[%s] %s: %s\n", timestamp, action, message)
	fmt.Print(logLine) // Affiche aussi dans la console
	f.WriteString(logLine)
}

// --- RÉCEPTION ---
func handleIncomingFile(conn net.Conn) {
	defer conn.Close()

	buf := make(chan string)
	go func() {
		b := make([]byte, 256)
		n, _ := conn.Read(b)
		buf <- string(b[:n])
	}()

	data := <-buf
	// Format du message : "COMMANDE:NOM_FICHIER"
	parts := strings.Split(data, ":")
	if len(parts) < 2 { return }

	command := parts[0]
	fileName := parts[1]

	if command == "DELETE" {
		os.Remove(filepath.Join(syncDir, fileName))
		logAction("RECEPTION", "Suppression de "+fileName)
		return
	}

	if command == "SYNC" {
		recentlyReceived[fileName] = time.Now()
		f, _ := os.Create(filepath.Join(syncDir, fileName))
		io.Copy(f, conn)
		f.Close()
		logAction("RECEPTION", "Fichier reçu: "+fileName)
	}
}

// --- SURVEILLANCE ET ENVOI ---
func startWatcher(remoteIP string) {
	watcher, _ := fsnotify.NewWatcher()
	defer watcher.Close()

	go func() {
		for {
			select {
			case event, ok := <-watcher.Events:
				if !ok { return }
				fileName := filepath.Base(event.Name)

				// GESTION SUPPRESSION
				if event.Op&fsnotify.Remove == fsnotify.Remove {
					logAction("WATCHER", "Suppression détectée: "+fileName)
					sendControlMessage(remoteIP, "DELETE", fileName)
				}

				// GESTION MODIFICATION / CRÉATION
				if event.Op&fsnotify.Write == fsnotify.Write || event.Op&fsnotify.Create == fsnotify.Create {
					if t, ok := recentlyReceived[fileName]; ok && time.Since(t) < 2*time.Second {
						continue
					}
					logAction("WATCHER", "Modification détectée: "+fileName)
					sendFile(remoteIP, event.Name)
				}
			}
		}
	}()
	watcher.Add(syncDir)
	select {}
}

func sendControlMessage(ip, command, fileName string) {
	conn, err := net.Dial("tcp", ip+":"+port)
	if err != nil { return }
	defer conn.Close()
	fmt.Fprintf(conn, "%s:%s", command, fileName)
}

func sendFile(ip, path string) {
	time.Sleep(100 * time.Millisecond)
	conn, err := net.Dial("tcp", ip+":"+port)
	if err != nil { return }
	defer conn.Close()

	fileName := filepath.Base(path)
	fmt.Fprintf(conn, "SYNC:%s", fileName)
	time.Sleep(50 * time.Millisecond)

	f, _ := os.Open(path)
	defer f.Close()
	io.Copy(conn, f)
}

func startServer() {
	l, _ := net.Listen("tcp", ":"+port)
	for {
		conn, _ := l.Accept()
		go handleIncomingFile(conn)
	}
}
