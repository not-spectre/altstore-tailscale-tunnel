package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func fixtureChecker(t *testing.T, tailscaleStatus int) healthChecker {
	t.Helper()
	root := t.TempDir()
	procRoot := filepath.Join(root, "proc")
	netRoot := filepath.Join(root, "net")
	if err := os.MkdirAll(filepath.Join(procRoot, "1234"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(procRoot, "1234", "comm"), []byte("sidestore-vpn\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(netRoot, "sidestore"), 0o755); err != nil {
		t.Fatal(err)
	}

	tailscaleServer := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		writer.WriteHeader(tailscaleStatus)
	}))
	t.Cleanup(tailscaleServer.Close)

	return healthChecker{
		procRoot: procRoot, netRoot: netRoot, tunName: "sidestore",
		tailscaleURL: tailscaleServer.URL, httpClient: tailscaleServer.Client(),
	}
}

func TestSnapshotHealthyWhenAllComponentsAreReady(t *testing.T) {
	status := fixtureChecker(t, http.StatusOK).snapshot()
	if !status.Healthy {
		t.Fatalf("expected healthy status, got %+v", status)
	}
}

func TestSnapshotUnhealthyWhenTailscaleIsNotReady(t *testing.T) {
	status := fixtureChecker(t, http.StatusServiceUnavailable).snapshot()
	if status.Healthy || status.Checks.TailscaleReady {
		t.Fatalf("expected Tailscale check to fail, got %+v", status)
	}
}

func TestSnapshotUnhealthyWhenReflectorProcessIsMissing(t *testing.T) {
	checker := fixtureChecker(t, http.StatusOK)
	if err := os.Remove(filepath.Join(checker.procRoot, "1234", "comm")); err != nil {
		t.Fatal(err)
	}
	status := checker.snapshot()
	if status.Healthy || status.Checks.ReflectorRunning {
		t.Fatalf("expected reflector process check to fail, got %+v", status)
	}
}

func TestSnapshotUnhealthyWhenTUNInterfaceIsMissing(t *testing.T) {
	checker := fixtureChecker(t, http.StatusOK)
	if err := os.Remove(filepath.Join(checker.netRoot, "sidestore")); err != nil {
		t.Fatal(err)
	}
	status := checker.snapshot()
	if status.Healthy || status.Checks.TUNInterfaceReady {
		t.Fatalf("expected TUN interface check to fail, got %+v", status)
	}
}

func TestStatusEndpointReturnsJSON(t *testing.T) {
	checker := fixtureChecker(t, http.StatusOK)
	request := httptest.NewRequest(http.MethodGet, "/status", nil)
	response := httptest.NewRecorder()
	checker.handler().ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("expected HTTP 200, got %d", response.Code)
	}
	var status healthStatus
	if err := json.Unmarshal(response.Body.Bytes(), &status); err != nil {
		t.Fatalf("expected JSON status, got error: %v", err)
	}
	if !status.Healthy {
		t.Fatalf("expected healthy JSON response, got %+v", status)
	}
}
