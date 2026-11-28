package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// ==================== API 状态接口 ====================

type apiStatusResponse struct {
	Current   *RequestInfo          `json:"current"`
	Errors    []ErrorInfo           `json:"errors"`
	Successes []SuccessInfo         `json:"successes"`
	Stats     map[string]ServerStat `json:"stats"`
	Cache     CacheStats            `json:"cache"`
	Timestamp string                `json:"timestamp"`
}

func handleAPIStatus(w http.ResponseWriter, logger *SimpleLogger, lb *LoadBalancer, cache *AudioCache) {
	status := logger.GetStatus()
	stats := lb.GetStats()
	cacheStats := cache.GetCacheStats()

	errors := reverseErrors(status.Errors)
	errors = sliceErrors(errors, 3)

	successes := reverseSuccesses(status.Successes)
	successes = sliceSuccesses(successes, 3)

	resp := apiStatusResponse{
		Current:   status.Current,
		Errors:    errors,
		Successes: successes,
		Stats:     stats,
		Cache:     cacheStats,
		Timestamp: time.Now().Format("15:04:05"),
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	json.NewEncoder(w).Encode(resp)
}

// ==================== TTS 请求处理 ====================

func handleTTS(w http.ResponseWriter, r *http.Request, cfg *Config, logger *SimpleLogger, lb *LoadBalancer, cache *AudioCache) {
	text := normalizeProxyValue(r.URL.Query().Get("text"))
	speed := r.URL.Query().Get("speed")
	format := r.URL.Query().Get("format")
	voice := normalizeProxyValue(r.URL.Query().Get("voice"))

	if speed == "" {
		speed = "1.0"
	}
	if format == "" {
		format = "wav"
	}
	if format != "wav" && format != "mp3" {
		http.Error(w, "Invalid format, supported: wav, mp3", http.StatusBadRequest)
		return
	}

	if text == "" {
		http.Error(w, "Missing text parameter", http.StatusBadRequest)
		return
	}
	if !hasSynthesizableContent(text) {
		http.Error(w, "Text contains only symbols, cannot synthesize", http.StatusBadRequest)
		return
	}

	logger.SetCurrentRequest(text, speed)

	// 检查缓存
	if cached := cache.Get(text, speed, format, voice); cached != nil {
		logger.AddSuccess("缓存", 0)
		if cached.ContentType != "" {
			w.Header().Set("Content-Type", cached.ContentType)
		}
		w.Header().Set("Content-Length", fmt.Sprintf("%d", len(cached.Audio)))
		w.Header().Set("X-Cache", "HIT")
		w.Write(cached.Audio)
		return
	}

	// 智能选择服务器
	selected := lb.SelectServer()

	result := tryServer(selected, text, speed, format, voice, cfg)
	if result.Success {
		logger.AddSuccess(selected, result.ResponseTime)
		lb.RecordSuccess(selected, result.ResponseTime)
		cache.Set(text, speed, format, voice, result.Data, result.ContentType)
		if result.ContentType != "" {
			w.Header().Set("Content-Type", result.ContentType)
		}
		w.Header().Set("Content-Length", fmt.Sprintf("%d", len(result.Data)))
		w.Header().Set("X-Cache", "MISS")
		w.Write(result.Data)
		return
	}

	logger.AddError(selected, result.Error, result.ResponseTime)
	lb.RecordFailure(selected)

	// 故障转移：尝试其他服务器
	for _, server := range cfg.Backends {
		if server == selected {
			continue
		}
		res := tryServer(server, text, speed, format, voice, cfg)
		if res.Success {
			logger.AddSuccess(server, res.ResponseTime)
			lb.RecordSuccess(server, res.ResponseTime)
			cache.Set(text, speed, format, voice, res.Data, res.ContentType)
			if res.ContentType != "" {
				w.Header().Set("Content-Type", res.ContentType)
			}
			w.Header().Set("Content-Length", fmt.Sprintf("%d", len(res.Data)))
			w.Header().Set("X-Cache", "MISS")
			w.Write(res.Data)
			return
		}
		logger.AddError(server, res.Error, res.ResponseTime)
		lb.RecordFailure(server)
	}

	http.Error(w, "All backend services unavailable", http.StatusBadGateway)
}

func normalizeProxyValue(value string) string {
	if value == "" || !strings.Contains(value, "%") {
		return value
	}

	decoded, err := url.QueryUnescape(value)
	if err != nil {
		return value
	}

	return decoded
}

// ==================== 路由注册 ====================

func registerRoutes(mux *http.ServeMux, cfg *Config, logger *SimpleLogger, lb *LoadBalancer, cache *AudioCache) {
	registerWebRoutes(mux)
	// CORS 和编码头
	withHeaders := func(h http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Access-Control-Allow-Origin", "*")
			h(w, r)
		}
	}

	// /log preserves legacy maintenance links and returns JSON to the workbench.
	mux.HandleFunc("/log", withHeaders(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		jsonResponse := strings.Contains(r.Header.Get("Accept"), "application/json")
		reply := func(message, redirect string) {
			if jsonResponse {
				w.Header().Set("Content-Type", "application/json; charset=utf-8")
				json.NewEncoder(w).Encode(map[string]string{"message": message})
				return
			}
			http.Redirect(w, r, redirect, http.StatusFound)
		}
		switch {
		case q.Get("clear") == "1":
			logger.Clear()
			reply("请求记录已清空，节点累计统计保持不变。", "/log")
		case q.Get("clear_cache") == "1":
			if !cache.ClearCache() {
				http.Error(w, "缓存未启用或清空失败，请检查 Redis 连接。", http.StatusServiceUnavailable)
				return
			}
			reply("音频缓存已清空。", "/log")
		case q.Get("clean_corrupted") == "1":
			if !cache.IsEnabled() {
				http.Error(w, "缓存未启用。", http.StatusServiceUnavailable)
				return
			}
			cleaned := cache.CleanCorruptedCache()
			reply(fmt.Sprintf("已清理 %d 个损坏缓存条目。", cleaned), fmt.Sprintf("/log?cleaned=%d", cleaned))
		default:
			showWeb(w)
		}
	}))

	// /api/status
	mux.HandleFunc("/api/status", withHeaders(func(w http.ResponseWriter, r *http.Request) {
		handleAPIStatus(w, logger, lb, cache)
	}))

	// /healthz
	mux.HandleFunc("/healthz", withHeaders(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Write([]byte(`{"status":"ok"}`))
	}))

	// /api
	mux.HandleFunc("/api", withHeaders(func(w http.ResponseWriter, r *http.Request) {
		handleTTS(w, r, cfg, logger, lb, cache)
	}))

	// / (root)
	mux.HandleFunc("/", withHeaders(func(w http.ResponseWriter, r *http.Request) {
		// 兼容 ?action= 参数（旧版 PHP 路由）
		action := r.URL.Query().Get("action")
		path := r.URL.Path

		switch {
		case action == "log":
			showWeb(w)
		case path == "/api/status" || action == "status":
			handleAPIStatus(w, logger, lb, cache)
		case path == "/api" || action == "api" || r.URL.Query().Get("text") != "":
			handleTTS(w, r, cfg, logger, lb, cache)
		case path == "/" && len(r.URL.Query()) == 0:
			showWeb(w)
		default:
			if strings.HasPrefix(path, "/api") || strings.HasPrefix(path, "/log") {
				// 已由上面处理
				return
			}
			http.NotFound(w, r)
		}
	}))
}
