package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
)

func main() {
	var (
		addr       = flag.String("addr", ":8080", "监听地址，例如 :8080")
		configPath = flag.String("config", "config.json", "配置文件路径")
	)
	flag.Parse()

	// 加载配置
	cfg, err := LoadConfig(*configPath)
	if err != nil {
		log.Fatalf("加载配置失败: %v", err)
	}
	if err := ensureFFmpegAvailable(cfg.FFmpegPath); err != nil {
		log.Fatalf("FFmpeg 不可用: %v", err)
	}

	log.Printf("🎵 TTS 代理服务 (Go 版本) 启动中...")
	log.Printf("📦 后端服务器: %d 个", len(cfg.Backends))
	for _, b := range cfg.Backends {
		log.Printf("   - %s", b)
	}
	log.Printf("💾 Redis 缓存: %s (%v)", func() string {
		if cfg.CacheEnabled {
			return "已启用"
		}
		return "已禁用"
	}(), fmt.Sprintf("%s:%d", cfg.RedisHost, cfg.RedisPort))
	log.Printf("🎬 FFmpeg: %s", cfg.FFmpegPath)
	log.Printf("⏱️  请求超时: %d 秒", cfg.Timeout)
	log.Printf("📊 统计文件: %s", cfg.StatsFile)

	// 初始化组件
	logger := NewSimpleLogger()
	lb := NewLoadBalancer(cfg)
	cache := NewAudioCache(cfg)

	if cache.IsEnabled() {
		log.Printf("✅ Redis 连接成功")
	} else if cfg.CacheEnabled {
		log.Printf("⚠️  Redis 连接失败，缓存已禁用")
	}

	// 注册路由
	mux := http.NewServeMux()
	registerRoutes(mux, cfg, logger, lb, cache)

	log.Printf("🚀 服务已启动，监听地址: http://localhost%s", *addr)
	log.Printf("   API:    http://localhost%s/api?text=你好&voice=zh-CN-YunjianNeural", *addr)
	log.Printf("   监控:   http://localhost%s/log", *addr)
	log.Printf("   状态:   http://localhost%s/api/status", *addr)

	if err := http.ListenAndServe(*addr, mux); err != nil {
		log.Fatalf("服务器启动失败: %v", err)
		os.Exit(1)
	}
}
