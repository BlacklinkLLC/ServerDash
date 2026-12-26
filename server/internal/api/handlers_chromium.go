package api

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"sync"

	"github.com/gorilla/websocket"
)

func writeChromiumMessage(conn *websocket.Conn, mu *sync.Mutex, message map[string]any) {
	payload, err := json.Marshal(message)
	if err != nil {
		return
	}
	mu.Lock()
	defer mu.Unlock()
	_ = conn.WriteMessage(websocket.TextMessage, payload)
}

func (s *Server) handleChromiumBrowser(w http.ResponseWriter, r *http.Request) {
	nodePath, err := exec.LookPath("node")
	if err != nil {
		writeError(w, http.StatusInternalServerError, errors.New("chromium browser requires node on the server"))
		return
	}
	script := filepath.Join(s.cfg.InstallDir, "web", "scripts", "chromium-bridge.mjs")
	if s.cfg.InstallDir == "" {
		script = "web/scripts/chromium-bridge.mjs"
	}
	if _, err := os.Stat(script); err != nil {
		writeError(w, http.StatusInternalServerError, errors.New("chromium browser bridge is not installed"))
		return
	}

	conn, err := s.upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	defer conn.Close()
	var writeMu sync.Mutex

	runtimeDir := os.Getenv("SERVERDASH_CHROMIUM_RUNTIME")
	if runtimeDir == "" {
		base := s.cfg.InstallDir
		if base == "" {
			base, _ = os.Getwd()
		}
		runtimeDir = filepath.Join(filepath.Dir(base), ".local", "lib", "serverdash-chromium")
	}
	env := os.Environ()
	if os.Getenv("SERVERDASH_PLAYWRIGHT_MODULE") == "" {
		env = append(env, "SERVERDASH_PLAYWRIGHT_MODULE="+filepath.Join(runtimeDir, "node_modules", "playwright", "index.mjs"))
	}
	if os.Getenv("PLAYWRIGHT_BROWSERS_PATH") == "" {
		env = append(env, "PLAYWRIGHT_BROWSERS_PATH="+filepath.Join(runtimeDir, "browsers"))
	}

	cmd := exec.Command(nodePath, script)
	cmd.Env = env
	stdin, err := cmd.StdinPipe()
	if err != nil {
		writeChromiumMessage(conn, &writeMu, map[string]any{"type": "error", "message": err.Error()})
		return
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		writeChromiumMessage(conn, &writeMu, map[string]any{"type": "error", "message": err.Error()})
		return
	}
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Start(); err != nil {
		writeChromiumMessage(conn, &writeMu, map[string]any{"type": "error", "message": err.Error()})
		return
	}

	done := make(chan struct{}, 2)
	go func() {
		defer func() { done <- struct{}{} }()
		scanner := bufio.NewScanner(stdout)
		scanner.Buffer(make([]byte, 64*1024), 8<<20)
		for scanner.Scan() {
			writeMu.Lock()
			err := conn.WriteMessage(websocket.TextMessage, scanner.Bytes())
			writeMu.Unlock()
			if err != nil {
				return
			}
		}
	}()
	go func() {
		defer func() { done <- struct{}{} }()
		for {
			_, message, err := conn.ReadMessage()
			if err != nil {
				return
			}
			if _, err := stdin.Write(append(message, '\n')); err != nil {
				return
			}
		}
	}()

	<-done
	_ = stdin.Close()
	_ = conn.Close()
	if cmd.Process != nil {
		_ = cmd.Process.Kill()
	}
	_ = cmd.Wait()
	if text := stderr.String(); text != "" {
		writeChromiumMessage(conn, &writeMu, map[string]any{"type": "error", "message": text})
	}
}
