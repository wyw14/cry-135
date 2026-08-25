package api_test

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/wyw14/cry-135/internal/api"
	"github.com/wyw14/cry-135/internal/service"
)

func webRoot(t *testing.T) string {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("caller unavailable")
	}
	return filepath.Join(filepath.Dir(file), "..", "..", "web")
}

func TestOperationalPagesAndAPIs(t *testing.T) {
	runtimeValue, _, err := service.RecoverRuntime(t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer runtimeValue.Close()
	server := httptest.NewServer(api.NewServer(runtimeValue, webRoot(t)).Handler())
	defer server.Close()
	paths := []string{"/healthz", "/api/operations", "/api/equipment", "/api/interlocks", "/api/incidents", "/web/operations.html", "/web/equipment.html", "/web/interlocks.html", "/web/incidents.html"}
	for _, path := range paths {
		response, err := http.Get(server.URL + path)
		if err != nil {
			t.Fatal(err)
		}
		response.Body.Close()
		if response.StatusCode != http.StatusOK {
			t.Fatalf("%s = %d", path, response.StatusCode)
		}
	}
}

func TestWebAssetsExist(t *testing.T) {
	for _, name := range []string{"operations.html", "equipment.html", "interlocks.html", "incidents.html", "app.css", "app.js"} {
		if _, err := os.Stat(filepath.Join(webRoot(t), name)); err != nil {
			t.Fatal(err)
		}
	}
}
