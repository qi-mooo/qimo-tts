package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func webTestMux(t *testing.T) (*http.ServeMux, *SimpleLogger) {
	t.Helper()
	cfg := DefaultConfig()
	cfg.Backends = []string{"127.0.0.1:5111"}
	cfg.StatsFile = filepath.Join(t.TempDir(), "stats.json")
	cfg.CacheEnabled = false
	logger := NewSimpleLogger()
	mux := http.NewServeMux()
	registerRoutes(mux, cfg, logger, NewLoadBalancer(cfg), NewAudioCache(cfg))
	return mux, logger
}

func TestEmbeddedWorkbenchRoutesAndAssets(t *testing.T) {
	mux, _ := webTestMux(t)
	for _, path := range []string{"/", "/log", "/log?cleaned=0", "/docs", "/?action=log"} {
		t.Run(path, func(t *testing.T) {
			response := httptest.NewRecorder()
			mux.ServeHTTP(response, httptest.NewRequest(http.MethodGet, path, nil))
			if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), `id="root"`) {
				t.Fatalf("page %s: status=%d body=%s", path, response.Code, response.Body)
			}
			if response.Header().Get("Cache-Control") != "no-cache" {
				t.Fatal("HTML must revalidate after deployments")
			}
		})
	}
	assetPaths := regexp.MustCompile(`(?:src|href)="(/assets/[^\"]+)"`).FindAllStringSubmatch(string(webIndex), -1)
	if len(assetPaths) < 2 {
		t.Fatal("expected compiled JS and CSS references")
	}
	for _, asset := range assetPaths {
		response := httptest.NewRecorder()
		mux.ServeHTTP(response, httptest.NewRequest(http.MethodGet, asset[1], nil))
		if response.Code != http.StatusOK || response.Body.Len() == 0 {
			t.Fatalf("missing embedded asset %s", asset[1])
		}
	}
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/not-a-page", nil))
	if response.Code != http.StatusNotFound {
		t.Fatal("unknown paths should remain 404")
	}
}

func TestMaintenanceJSONAndLegacyRedirect(t *testing.T) {
	mux, logger := webTestMux(t)
	logger.AddSuccess("test", 12)
	request := httptest.NewRequest(http.MethodGet, "/log?clear=1", nil)
	request.Header.Set("Accept", "application/json")
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)
	var result map[string]string
	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil || result["message"] == "" {
		t.Fatalf("expected JSON maintenance result: %s", response.Body)
	}
	if len(logger.GetStatus().Successes) != 0 {
		t.Fatal("records were not cleared")
	}
	legacy := httptest.NewRecorder()
	mux.ServeHTTP(legacy, httptest.NewRequest(http.MethodGet, "/log?clear=1", nil))
	if legacy.Code != http.StatusFound || legacy.Header().Get("Location") != "/log" {
		t.Fatal("legacy links must still redirect")
	}
	for _, query := range []string{"clear_cache=1", "clean_corrupted=1"} {
		response := httptest.NewRecorder()
		mux.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/log?"+query, nil))
		if response.Code != http.StatusServiceUnavailable {
			t.Fatal("disabled cache must not report successful maintenance")
		}
	}
}
