package main

import (
	"crypto/rand"
	"embed"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"math/big"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"

	qrcode "github.com/skip2/go-qrcode"
)

//go:embed web/index.html
var webFS embed.FS

type FileItem struct {
	Name    string `json:"name"`
	Size    int64  `json:"size"`
	ModTime string `json:"modTime"`
}

type NoteItem struct {
	ID      int64  `json:"id"`
	Text    string `json:"text"`
	Sender  string `json:"sender"`
	Created string `json:"created"`
}

type AppState struct {
	mu       sync.RWMutex
	shareDir string
	port     int
	ips      []string
	activeIP string
	pin      string // empty means PIN disabled
	notes    []NoteItem
	nextID   int64
}

var state = &AppState{
	notes:  make([]NoteItem, 0),
	nextID: 1,
}

func main() {
	shareDir := getShareDir()
	if err := os.MkdirAll(shareDir, 0755); err != nil {
		log.Fatalf("Gagal membuat folder %s: %v", shareDir, err)
	}
	state.shareDir = shareDir

	ips := detectLocalIPs()
	state.ips = ips
	if len(ips) > 0 {
		state.activeIP = ips[0]
	} else {
		state.activeIP = "127.0.0.1"
	}

	listener, port, err := listenAvailablePort(8080, 8099)
	if err != nil {
		log.Fatalf("Gagal membuka port lokal: %v", err)
	}
	state.port = port

	mux := http.NewServeMux()
	mux.HandleFunc("/", handleIndex)
	mux.HandleFunc("/api/info", handleInfo)
	mux.HandleFunc("/api/qr", handleQR)
	mux.HandleFunc("/api/files", handleFiles)
	mux.HandleFunc("/api/upload", handleUpload)
	mux.HandleFunc("/api/download/", handleDownload)
	mux.HandleFunc("/api/delete/", handleDelete)
	mux.HandleFunc("/api/notes", handleNotes)
	mux.HandleFunc("/api/pin", handlePin)
	mux.HandleFunc("/api/open-folder", handleOpenFolder)
	mux.HandleFunc("/api/select-ip", handleSelectIP)
	mux.HandleFunc("/api/shutdown", handleShutdown)

	localURL := fmt.Sprintf("http://127.0.0.1:%d", port)
	lanURL := fmt.Sprintf("http://%s:%d", state.activeIP, port)

	fmt.Println("==========================================")
	fmt.Println("  KilatShare aktif (100% offline LAN)")
	fmt.Println("  Folder  :", shareDir)
	fmt.Println("  Laptop  :", localURL)
	fmt.Println("  HP/WiFi :", lanURL)
	fmt.Println("==========================================")
	fmt.Println("Biarkan jendela ini terbuka selama transfer.")

	// Automatically open browser on laptop
	go func() {
		time.Sleep(350 * time.Millisecond)
		openBrowser(localURL)
	}()

	server := &http.Server{
		Handler:           mux,
		ReadHeaderTimeout: 30 * time.Second,
	}
	if err := server.Serve(listener); err != nil && err != http.ErrServerClosed {
		log.Fatalf("Server berhenti: %v", err)
	}
}

func getShareDir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return filepath.Join(".", "KilatShare")
	}
	return filepath.Join(home, "Downloads", "KilatShare")
}

func listenAvailablePort(start, end int) (net.Listener, int, error) {
	for p := start; p <= end; p++ {
		ln, err := net.Listen("tcp", fmt.Sprintf("0.0.0.0:%d", p))
		if err == nil {
			return ln, p, nil
		}
	}
	ln, err := net.Listen("tcp", "0.0.0.0:0")
	if err != nil {
		return nil, 0, err
	}
	return ln, ln.Addr().(*net.TCPAddr).Port, nil
}

func detectLocalIPs() []string {
	var preferred []string
	var others []string

	ifaces, err := net.Interfaces()
	if err != nil {
		return nil
	}

	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		name := strings.ToLower(iface.Name)
		if strings.Contains(name, "docker") || strings.Contains(name, "veth") ||
			strings.Contains(name, "vbox") || strings.Contains(name, "vmnet") ||
			strings.Contains(name, "virbr") || strings.Contains(name, "tun") {
			continue
		}

		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		for _, addr := range addrs {
			ipNet, ok := addr.(*net.IPNet)
			if !ok || ipNet.IP == nil {
				continue
			}
			ip := ipNet.IP.To4()
			if ip == nil || ip.IsLoopback() || ip.IsLinkLocalUnicast() {
				continue
			}
			s := ip.String()
			// Prioritize Wi-Fi / Phone hotspot ranges
			if strings.HasPrefix(s, "192.168.43.") ||
				strings.HasPrefix(s, "192.168.137.") ||
				strings.HasPrefix(s, "172.20.10.") ||
				strings.HasPrefix(s, "192.168.") {
				preferred = append(preferred, s)
			} else {
				others = append(others, s)
			}
		}
	}
	return append(preferred, others...)
}

func isLocalhost(r *http.Request) bool {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

func checkAuth(r *http.Request) bool {
	if isLocalhost(r) {
		return true
	}
	state.mu.RLock()
	pin := state.pin
	state.mu.RUnlock()
	if pin == "" {
		return true
	}
	if r.Header.Get("X-Pin") == pin {
		return true
	}
	if r.URL.Query().Get("pin") == pin {
		return true
	}
	return false
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	data, err := webFS.ReadFile("web/index.html")
	if err != nil {
		http.Error(w, "UI tidak ditemukan", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(data)
}

func handleInfo(w http.ResponseWriter, r *http.Request) {
	freshIPs := detectLocalIPs()
	state.mu.Lock()
	if len(freshIPs) > 0 {
		state.ips = freshIPs
		found := false
		for _, ip := range freshIPs {
			if ip == state.activeIP {
				found = true
				break
			}
		}
		if !found {
			state.activeIP = freshIPs[0]
		}
	}
	activeIP := state.activeIP
	ips := append([]string(nil), state.ips...)
	port := state.port
	shareDir := state.shareDir
	hasPin := state.pin != ""
	pin := ""
	if isLocalhost(r) {
		pin = state.pin
	}
	state.mu.Unlock()

	writeJSON(w, http.StatusOK, map[string]any{
		"isLocal":    isLocalhost(r),
		"activeIp":   activeIP,
		"ips":        ips,
		"port":       port,
		"lanUrl":     fmt.Sprintf("http://%s:%d", activeIP, port),
		"shareDir":   shareDir,
		"pinEnabled": hasPin,
		"pin":        pin,
		"os":         runtime.GOOS,
	})
}

func handleQR(w http.ResponseWriter, r *http.Request) {
	state.mu.RLock()
	activeIP := state.activeIP
	port := state.port
	pin := state.pin
	state.mu.RUnlock()

	target := fmt.Sprintf("http://%s:%d", activeIP, port)
	if pin != "" && isLocalhost(r) {
		target = fmt.Sprintf("%s/?pin=%s", target, pin)
	}

	png, err := qrcode.Encode(target, qrcode.Medium, 256)
	if err != nil {
		http.Error(w, "Gagal membuat QR", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(png)
}

func handleFiles(w http.ResponseWriter, r *http.Request) {
	if !checkAuth(r) {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "PIN salah atau belum diisi"})
		return
	}
	entries, err := os.ReadDir(state.shareDir)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Gagal membaca folder"})
		return
	}
	var files []FileItem
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		files = append(files, FileItem{
			Name:    e.Name(),
			Size:    info.Size(),
			ModTime: info.ModTime().Format("02 Jan 15:04"),
		})
	}
	sort.Slice(files, func(i, j int) bool {
		return strings.ToLower(files[i].Name) < strings.ToLower(files[j].Name)
	})
	if files == nil {
		files = []FileItem{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"files": files})
}

func sanitizeFilename(name string) string {
	name = strings.ReplaceAll(name, "\\", "/")
	name = filepath.Base(name)
	name = strings.TrimSpace(name)
	if name == "" || name == "." || name == "/" {
		return fmt.Sprintf("file_%d", time.Now().Unix())
	}
	return name
}

func uniqueFilePath(dir, filename string) string {
	target := filepath.Join(dir, filename)
	if _, err := os.Stat(target); os.IsNotExist(err) {
		return target
	}
	ext := filepath.Ext(filename)
	base := strings.TrimSuffix(filename, ext)
	for i := 1; i < 1000; i++ {
		candidate := filepath.Join(dir, fmt.Sprintf("%s (%d)%s", base, i, ext))
		if _, err := os.Stat(candidate); os.IsNotExist(err) {
			return candidate
		}
	}
	return filepath.Join(dir, fmt.Sprintf("%d_%s", time.Now().Unix(), filename))
}

func handleUpload(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "Gunakan POST"})
		return
	}
	if !checkAuth(r) {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "PIN salah atau belum diisi"})
		return
	}

	// Stream multipart upload directly to disk so large videos stay light on RAM
	mr, err := r.MultipartReader()
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Format upload tidak valid"})
		return
	}

	buf := make([]byte, 256*1024)
	var saved []string

	for {
		part, err := mr.NextPart()
		if err == io.EOF {
			break
		}
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Upload terputus: " + err.Error()})
			return
		}
		if part.FileName() == "" {
			_ = part.Close()
			continue
		}

		cleanName := sanitizeFilename(part.FileName())
		dstPath := uniqueFilePath(state.shareDir, cleanName)
		dst, err := os.Create(dstPath)
		if err != nil {
			_ = part.Close()
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Gagal menyimpan file"})
			return
		}

		_, copyErr := io.CopyBuffer(dst, part, buf)
		closeErr := dst.Close()
		_ = part.Close()

		if copyErr != nil || closeErr != nil {
			_ = os.Remove(dstPath)
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Gagal menulis file"})
			return
		}
		saved = append(saved, filepath.Base(dstPath))
	}

	writeJSON(w, http.StatusOK, map[string]any{"saved": saved})
}

func handleDownload(w http.ResponseWriter, r *http.Request) {
	if !checkAuth(r) {
		http.Error(w, "PIN salah atau belum diisi", http.StatusUnauthorized)
		return
	}
	rawName := strings.TrimPrefix(r.URL.Path, "/api/download/")
	cleanName := sanitizeFilename(rawName)
	fullPath := filepath.Join(state.shareDir, cleanName)

	info, err := os.Stat(fullPath)
	if err != nil || info.IsDir() {
		http.NotFound(w, r)
		return
	}

	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, strings.ReplaceAll(cleanName, `"`, "")))
	http.ServeFile(w, r, fullPath)
}

func handleDelete(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete && r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "Method tidak diizinkan"})
		return
	}
	if !checkAuth(r) {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "PIN salah atau belum diisi"})
		return
	}
	rawName := strings.TrimPrefix(r.URL.Path, "/api/delete/")
	cleanName := sanitizeFilename(rawName)
	fullPath := filepath.Join(state.shareDir, cleanName)

	if err := os.Remove(fullPath); err != nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "File tidak ditemukan"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func handleNotes(w http.ResponseWriter, r *http.Request) {
	if !checkAuth(r) {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "PIN salah atau belum diisi"})
		return
	}
	if r.Method == http.MethodGet {
		state.mu.RLock()
		notes := append([]NoteItem(nil), state.notes...)
		state.mu.RUnlock()
		writeJSON(w, http.StatusOK, map[string]any{"notes": notes})
		return
	}
	if r.Method == http.MethodPost {
		var body struct {
			Text string `json:"text"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Teks tidak valid"})
			return
		}
		text := strings.TrimSpace(body.Text)
		if text == "" {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Teks kosong"})
			return
		}
		sender := "HP"
		if isLocalhost(r) {
			sender = "Laptop"
		}
		state.mu.Lock()
		item := NoteItem{
			ID:      state.nextID,
			Text:    text,
			Sender:  sender,
			Created: time.Now().Format("15:04"),
		}
		state.nextID++
		state.notes = append([]NoteItem{item}, state.notes...)
		if len(state.notes) > 20 {
			state.notes = state.notes[:20]
		}
		state.mu.Unlock()
		writeJSON(w, http.StatusOK, item)
		return
	}
	writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "Method tidak diizinkan"})
}

func generatePin4() string {
	n, err := rand.Int(rand.Reader, big.NewInt(10000))
	if err != nil {
		return "4821"
	}
	return fmt.Sprintf("%04d", n.Int64())
}

func handlePin(w http.ResponseWriter, r *http.Request) {
	if !isLocalhost(r) {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "Hanya bisa diatur dari laptop"})
		return
	}
	var body struct {
		Enabled bool `json:"enabled"`
	}
	_ = json.NewDecoder(r.Body).Decode(&body)

	state.mu.Lock()
	if body.Enabled {
		state.pin = generatePin4()
	} else {
		state.pin = ""
	}
	pin := state.pin
	state.mu.Unlock()

	writeJSON(w, http.StatusOK, map[string]any{
		"pinEnabled": pin != "",
		"pin":        pin,
	})
}

func handleSelectIP(w http.ResponseWriter, r *http.Request) {
	if !isLocalhost(r) {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "Hanya bisa diatur dari laptop"})
		return
	}
	var body struct {
		IP string `json:"ip"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.IP == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "IP tidak valid"})
		return
	}
	state.mu.Lock()
	state.activeIP = body.IP
	port := state.port
	state.mu.Unlock()

	writeJSON(w, http.StatusOK, map[string]any{
		"activeIp": body.IP,
		"lanUrl":   fmt.Sprintf("http://%s:%d", body.IP, port),
	})
}

func handleOpenFolder(w http.ResponseWriter, r *http.Request) {
	if !isLocalhost(r) {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "Hanya tersedia di laptop"})
		return
	}
	openFolder(state.shareDir)
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func handleShutdown(w http.ResponseWriter, r *http.Request) {
	if !isLocalhost(r) {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "Hanya tersedia di laptop"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
	go func() {
		time.Sleep(300 * time.Millisecond)
		os.Exit(0)
	}()
}

func openBrowser(u string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", u)
	default:
		cmd = exec.Command("xdg-open", u)
	}
	_ = cmd.Start()
}

func openFolder(dir string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("explorer", dir)
	default:
		cmd = exec.Command("xdg-open", dir)
	}
	_ = cmd.Start()
}
