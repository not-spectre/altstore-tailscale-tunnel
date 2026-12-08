package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	defaultListenAddr = ":9003"
	defaultProcRoot   = "/proc"
	defaultNetRoot    = "/sys/class/net"
	defaultTunName    = "sidestore"
	defaultTailscale  = "http://127.0.0.1:9002/healthz"
	reflectorComm     = "sidestore-vpn"
)

type checkResults struct {
	TailscaleReady    bool `json:"tailscale_ready"`
	ReflectorRunning  bool `json:"reflector_process"`
	TUNInterfaceReady bool `json:"tun_interface"`
}

type healthStatus struct {
	Healthy   bool         `json:"healthy"`
	CheckedAt time.Time    `json:"checked_at"`
	Checks    checkResults `json:"checks"`
}

type healthChecker struct {
	procRoot     string
	netRoot      string
	tunName      string
	tailscaleURL string
	httpClient   *http.Client
}

func newHealthChecker() healthChecker {
	return healthChecker{
		procRoot:     envOrDefault("ALTSTORE_PROC_ROOT", defaultProcRoot),
		netRoot:      envOrDefault("ALTSTORE_NET_ROOT", defaultNetRoot),
		tunName:      envOrDefault("ALTSTORE_TUN_NAME", defaultTunName),
		tailscaleURL: envOrDefault("ALTSTORE_TAILSCALE_HEALTH_URL", defaultTailscale),
		httpClient:   &http.Client{Timeout: 3 * time.Second},
	}
}

func envOrDefault(name, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(name)); value != "" {
		return value
	}
	return fallback
}

func (c healthChecker) snapshot() healthStatus {
	checks := checkResults{
		TailscaleReady:    c.tailscaleReady(),
		ReflectorRunning:  reflectorProcessRunning(c.procRoot),
		TUNInterfaceReady: tunInterfaceExists(c.netRoot, c.tunName),
	}
	return healthStatus{
		Healthy:   checks.TailscaleReady && checks.ReflectorRunning && checks.TUNInterfaceReady,
		CheckedAt: time.Now().UTC(),
		Checks:    checks,
	}
}

func (c healthChecker) tailscaleReady() bool {
	request, err := http.NewRequest(http.MethodGet, c.tailscaleURL, nil)
	if err != nil {
		return false
	}
	response, err := c.httpClient.Do(request)
	if err != nil {
		return false
	}
	defer response.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(response.Body, 1024))
	return response.StatusCode >= http.StatusOK && response.StatusCode < http.StatusMultipleChoices
}

func reflectorProcessRunning(procRoot string) bool {
	entries, err := os.ReadDir(procRoot)
	if err != nil {
		return false
	}
	for _, entry := range entries {
		if !entry.IsDir() || !isNumeric(entry.Name()) {
			continue
		}
		comm, err := os.ReadFile(filepath.Join(procRoot, entry.Name(), "comm"))
		if err == nil && strings.TrimSpace(string(comm)) == reflectorComm {
			return true
		}
	}
	return false
}

func isNumeric(value string) bool {
	if value == "" {
		return false
	}
	for _, character := range value {
		if character < '0' || character > '9' {
			return false
		}
	}
	return true
}

func tunInterfaceExists(netRoot, tunName string) bool {
	info, err := os.Stat(filepath.Join(netRoot, tunName))
	return err == nil && info.IsDir()
}

func (c healthChecker) handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", func(writer http.ResponseWriter, request *http.Request) {
		if request.Method != http.MethodGet && request.Method != http.MethodHead {
			http.Error(writer, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		status := c.snapshot()
		if !status.Healthy {
			http.Error(writer, "unhealthy", http.StatusServiceUnavailable)
			return
		}
		writer.WriteHeader(http.StatusOK)
		if request.Method != http.MethodHead {
			_, _ = fmt.Fprintln(writer, "healthy")
		}
	})
	mux.HandleFunc("/status", func(writer http.ResponseWriter, request *http.Request) {
		if request.Method != http.MethodGet && request.Method != http.MethodHead {
			http.Error(writer, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		status := c.snapshot()
		writer.Header().Set("Content-Type", "application/json; charset=utf-8")
		if !status.Healthy {
			writer.WriteHeader(http.StatusServiceUnavailable)
		}
		if request.Method != http.MethodHead {
			if err := json.NewEncoder(writer).Encode(status); err != nil {
				log.Printf("ERROR: could not encode diagnostics response: %v", err)
			}
		}
	})
	return mux
}

func logStatus(status healthStatus) {
	level := "INFO"
	if !status.Healthy {
		level = "WARNING"
	}
	log.Printf("%s: health diagnostics: tailscale_ready=%t reflector_process=%t tun_interface=%t",
		level, status.Checks.TailscaleReady, status.Checks.ReflectorRunning, status.Checks.TUNInterfaceReady)
}

func main() {
	checker := newHealthChecker()
	listenAddr := envOrDefault("ALTSTORE_HEALTH_ADDR", defaultListenAddr)
	server := &http.Server{
		Addr:              listenAddr,
		Handler:           checker.handler(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Printf("AltStore Tailscale Tunnel diagnostics listening on %s", listenAddr)
	log.Printf("Diagnostics endpoints: /healthz (health) and /status (detailed checks)")

	go func() {
		time.Sleep(15 * time.Second)
		logStatus(checker.snapshot())
		ticker := time.NewTicker(60 * time.Second)
		defer ticker.Stop()
		for range ticker.C {
			logStatus(checker.snapshot())
		}
	}()

	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatalf("ERROR: diagnostics server failed: %v", err)
	}
}
