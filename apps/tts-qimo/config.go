package main

import (
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	defaultPort           = "5000"
	defaultNarrationVoice = "zh-CN-YunjianNeural"
	defaultDialogueVoice  = "zh-CN-XiaoyiNeural"
	defaultSpeed          = 1.2
	defaultCacheSizeLimit = 10 * 1024 * 1024
	defaultCacheTTL       = 20 * time.Minute
	defaultMaxConcurrency = 10
	defaultConnectTimeout = 10 * time.Second
	defaultReceiveTimeout = 60 * time.Second
)

type config struct {
	ListenAddr     string
	Proxy          string
	CacheSizeLimit int
	CacheTTL       time.Duration
	MaxConcurrency int
	ConnectTimeout time.Duration
	ReceiveTimeout time.Duration
}

func loadConfig() config {
	port := strings.TrimSpace(getenvAny("PORT", defaultPort))

	return config{
		ListenAddr:     ":" + port,
		Proxy:          resolveProxyFromEnv(),
		CacheSizeLimit: getenvInt("CACHE_SIZE_LIMIT_BYTES", defaultCacheSizeLimit),
		CacheTTL:       getenvDurationSeconds("CACHE_TIME_LIMIT_SECONDS", defaultCacheTTL),
		MaxConcurrency: getenvInt("MAX_CONCURRENCY", defaultMaxConcurrency),
		ConnectTimeout: getenvDurationSeconds("CONNECT_TIMEOUT_SECONDS", defaultConnectTimeout),
		ReceiveTimeout: getenvDurationSeconds("RECEIVE_TIMEOUT_SECONDS", defaultReceiveTimeout),
	}
}

func resolveProxyFromEnv() string {
	for _, key := range []string{"TTS_PROXY", "ALL_PROXY", "HTTPS_PROXY", "HTTP_PROXY", "all_proxy", "https_proxy", "http_proxy"} {
		if value := strings.TrimSpace(os.Getenv(key)); value != "" {
			return value
		}
	}

	host := strings.TrimSpace(getenvAny("SOCKS5_PROXY_HOST", ""))
	if host == "" {
		return ""
	}

	port := strings.TrimSpace(getenvAny("SOCKS5_PROXY_PORT", "1080"))
	user := strings.TrimSpace(getenvAny("SOCKS5_PROXY_USERNAME", ""))
	pass := getenvAny("SOCKS5_PROXY_PASSWORD", "")

	proxyURL := &url.URL{
		Scheme: "socks5",
		Host:   fmt.Sprintf("%s:%s", host, port),
	}

	if user != "" {
		proxyURL.User = url.UserPassword(user, pass)
	}

	return proxyURL.String()
}

func getenvAny(key string, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}

func getenvInt(key string, fallback int) int {
	value := strings.TrimSpace(getenvAny(key, ""))
	if value == "" {
		return fallback
	}

	parsed, err := strconv.Atoi(value)
	if err != nil || parsed <= 0 {
		return fallback
	}

	return parsed
}

func getenvDurationSeconds(key string, fallback time.Duration) time.Duration {
	value := strings.TrimSpace(getenvAny(key, ""))
	if value == "" {
		return fallback
	}

	parsed, err := strconv.Atoi(value)
	if err != nil || parsed <= 0 {
		return fallback
	}

	return time.Duration(parsed) * time.Second
}
