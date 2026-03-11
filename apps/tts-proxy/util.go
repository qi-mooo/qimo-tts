package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math"
	"math/rand"
	"net/http"
	"net/url"
	"os"
	"sort"
	"sync"
	"time"
)

// ==================== 配置 ====================

type Config struct {
	Backends             []string `json:"backends"`
	Timeout              int      `json:"timeout"`
	UserAgent            string   `json:"user_agent"`
	StatsFile            string   `json:"stats_file"`
	WeightDecay          float64  `json:"weight_decay"`
	InitialWeight        float64  `json:"initial_weight"`
	SuccessBonus         float64  `json:"success_bonus"`
	FailurePenalty       float64  `json:"failure_penalty"`
	CacheEnabled         bool     `json:"cache_enabled"`
	RedisHost            string   `json:"redis_host"`
	RedisPort            int      `json:"redis_port"`
	RedisPassword        string   `json:"redis_password"`
	RedisDatabase        int      `json:"redis_database"`
	CachePrefix          string   `json:"cache_prefix"`
	CacheTTL             int      `json:"cache_ttl"`
	CacheCleanupInterval int      `json:"cache_cleanup_interval"`
	MaxCacheSize         int64    `json:"max_cache_size"`
}

func DefaultConfig() *Config {
	return &Config{
		Backends: []string{
			"64.118.140.14:5111",
			"64.118.152.23:5111",
			"64.118.144.118:5111",
			"64.118.128.75:5111",
		},
		Timeout:              10,
		UserAgent:            "Legado-TTS-Proxy/1.0",
		StatsFile:            "server_stats.json",
		WeightDecay:          0.9,
		InitialWeight:        1.0,
		SuccessBonus:         0.1,
		FailurePenalty:       0.3,
		CacheEnabled:         true,
		RedisHost:            "127.0.0.1",
		RedisPort:            6379,
		RedisPassword:        "",
		RedisDatabase:        0,
		CachePrefix:          "tts:",
		CacheTTL:             86400,
		CacheCleanupInterval: 3600,
		MaxCacheSize:         100 * 1024 * 1024,
	}
}

func LoadConfig(path string) (*Config, error) {
	cfg := DefaultConfig()
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return cfg, nil
		}
		return nil, err
	}
	if err := json.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("解析配置文件失败: %w", err)
	}
	return cfg, nil
}

// ==================== 负载均衡 ====================

type ServerStat struct {
	Weight       float64 `json:"weight"`
	SuccessCount int     `json:"success_count"`
	ErrorCount   int     `json:"error_count"`
	LastUsed     int64   `json:"last_used"`
}

type LoadBalancer struct {
	config    *Config
	statsFile string
	mu        sync.RWMutex
	stats     map[string]*ServerStat
}

func NewLoadBalancer(cfg *Config) *LoadBalancer {
	lb := &LoadBalancer{
		config:    cfg,
		statsFile: cfg.StatsFile,
	}
	lb.loadStats()
	return lb
}

func (lb *LoadBalancer) loadStats() {
	lb.mu.Lock()
	defer lb.mu.Unlock()

	data, err := os.ReadFile(lb.statsFile)
	if err != nil || len(data) == 0 {
		lb.initStats()
		return
	}

	var stats map[string]*ServerStat
	if err := json.Unmarshal(data, &stats); err != nil {
		lb.initStats()
		return
	}

	// 确保所有已配置的后端都存在于统计中
	for _, backend := range lb.config.Backends {
		if _, ok := stats[backend]; !ok {
			stats[backend] = &ServerStat{
				Weight: lb.config.InitialWeight,
			}
		}
	}
	lb.stats = stats
}

func (lb *LoadBalancer) initStats() {
	lb.stats = make(map[string]*ServerStat)
	for _, backend := range lb.config.Backends {
		lb.stats[backend] = &ServerStat{
			Weight: lb.config.InitialWeight,
		}
	}
	lb.saveStatsLocked()
}

func (lb *LoadBalancer) saveStatsLocked() {
	data, err := json.MarshalIndent(lb.stats, "", "    ")
	if err != nil {
		log.Printf("序列化统计数据失败: %v", err)
		return
	}
	if err := os.WriteFile(lb.statsFile, data, 0644); err != nil {
		log.Printf("保存统计数据失败: %v", err)
	}
}

func (lb *LoadBalancer) GetStats() map[string]ServerStat {
	lb.mu.RLock()
	defer lb.mu.RUnlock()
	result := make(map[string]ServerStat, len(lb.stats))
	for k, v := range lb.stats {
		result[k] = *v
	}
	return result
}

func (lb *LoadBalancer) SelectServer() string {
	lb.mu.RLock()
	defer lb.mu.RUnlock()

	type weighted struct {
		server string
		weight float64
	}

	var items []weighted
	totalWeight := 0.0
	for server, stat := range lb.stats {
		w := math.Max(0.1, stat.Weight)
		items = append(items, weighted{server, w})
		totalWeight += w
	}

	r := rand.Float64() * totalWeight
	current := 0.0
	for _, item := range items {
		current += item.weight
		if r <= current {
			return item.server
		}
	}
	if len(items) > 0 {
		return items[0].server
	}
	return ""
}

func (lb *LoadBalancer) RecordSuccess(server string, responseTime float64) {
	lb.mu.Lock()
	defer lb.mu.Unlock()
	if stat, ok := lb.stats[server]; ok {
		stat.SuccessCount++
		stat.Weight = math.Min(2.0, stat.Weight+lb.config.SuccessBonus)
		stat.LastUsed = time.Now().Unix()
		lb.saveStatsLocked()
	}
}

func (lb *LoadBalancer) RecordFailure(server string) {
	lb.mu.Lock()
	defer lb.mu.Unlock()
	if stat, ok := lb.stats[server]; ok {
		stat.ErrorCount++
		stat.Weight = math.Max(0.1, stat.Weight-lb.config.FailurePenalty)
		lb.saveStatsLocked()
	}
}

func (lb *LoadBalancer) DecayWeights() {
	lb.mu.Lock()
	defer lb.mu.Unlock()
	for _, stat := range lb.stats {
		stat.Weight = math.Max(0.1, stat.Weight*lb.config.WeightDecay)
	}
	lb.saveStatsLocked()
}

// ==================== 日志/状态 ====================

type RequestInfo struct {
	Text  string `json:"text"`
	Speed string `json:"speed"`
	Time  string `json:"time"`
}

type ErrorInfo struct {
	Server       string  `json:"server"`
	Error        string  `json:"error"`
	Time         string  `json:"time"`
	ResponseTime float64 `json:"responseTime"`
}

type SuccessInfo struct {
	Server       string  `json:"server"`
	Time         string  `json:"time"`
	ResponseTime float64 `json:"responseTime"`
}

type SimpleLogger struct {
	mu             sync.RWMutex
	currentRequest *RequestInfo
	errors         []ErrorInfo
	successes      []SuccessInfo
}

func NewSimpleLogger() *SimpleLogger {
	return &SimpleLogger{}
}

func (l *SimpleLogger) SetCurrentRequest(text, speed string) {
	l.mu.Lock()
	defer l.mu.Unlock()

	display := []rune(text)
	suffix := ""
	if len(display) > 50 {
		display = display[:50]
		suffix = "..."
	}
	l.currentRequest = &RequestInfo{
		Text:  string(display) + suffix,
		Speed: speed,
		Time:  time.Now().Format("15:04:05"),
	}
}

func (l *SimpleLogger) AddError(server, errMsg string, responseTime float64) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.errors = append(l.errors, ErrorInfo{
		Server:       server,
		Error:        errMsg,
		Time:         time.Now().Format("15:04:05"),
		ResponseTime: responseTime,
	})
	if len(l.errors) > 10000 {
		l.errors = l.errors[len(l.errors)-10000:]
	}
}

func (l *SimpleLogger) AddSuccess(server string, responseTime float64) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.successes = append(l.successes, SuccessInfo{
		Server:       server,
		Time:         time.Now().Format("15:04:05"),
		ResponseTime: responseTime,
	})
	if len(l.successes) > 10000 {
		l.successes = l.successes[len(l.successes)-10000:]
	}
}

type LogStatus struct {
	Current   *RequestInfo  `json:"current"`
	Errors    []ErrorInfo   `json:"errors"`
	Successes []SuccessInfo `json:"successes"`
}

func (l *SimpleLogger) GetStatus() LogStatus {
	l.mu.RLock()
	defer l.mu.RUnlock()

	errors := l.errors
	if len(errors) > 10 {
		errors = errors[len(errors)-10:]
	}
	successes := l.successes
	if len(successes) > 10 {
		successes = successes[len(successes)-10:]
	}

	return LogStatus{
		Current:   l.currentRequest,
		Errors:    errors,
		Successes: successes,
	}
}

func (l *SimpleLogger) Clear() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.currentRequest = nil
	l.errors = nil
	l.successes = nil
}

// ==================== 缓存 ====================

type CachedAudio struct {
	Audio       []byte `json:"audio"`
	ContentType string `json:"content_type"`
	Size        int    `json:"size"`
	Created     int64  `json:"created"`
	Format      string `json:"format"`
	Voice       string `json:"voice"`
}

type CacheStats struct {
	Enabled       bool   `json:"enabled"`
	TotalKeys     int    `json:"total_keys"`
	TotalSize     int64  `json:"total_size"`
	FormattedSize string `json:"formatted_size"`
}

// ==================== 格式化字节 ====================

func formatBytes(bytes int64) string {
	units := []string{"B", "KB", "MB", "GB"}
	if bytes <= 0 {
		return "0 B"
	}
	pow := int(math.Log(float64(bytes)) / math.Log(1024))
	if pow >= len(units) {
		pow = len(units) - 1
	}
	val := float64(bytes) / math.Pow(1024, float64(pow))
	return fmt.Sprintf("%.2f %s", val, units[pow])
}

// ==================== 排序辅助 ====================

func reverseErrors(s []ErrorInfo) []ErrorInfo {
	result := make([]ErrorInfo, len(s))
	for i, v := range s {
		result[len(s)-1-i] = v
	}
	return result
}

func reverseSuccesses(s []SuccessInfo) []SuccessInfo {
	result := make([]SuccessInfo, len(s))
	for i, v := range s {
		result[len(s)-1-i] = v
	}
	return result
}

func sliceErrors(s []ErrorInfo, n int) []ErrorInfo {
	if len(s) <= n {
		return s
	}
	return s[:n]
}

func sliceSuccesses(s []SuccessInfo, n int) []SuccessInfo {
	if len(s) <= n {
		return s
	}
	return s[:n]
}

// ==================== TTS 请求处理 ====================

type ServerResult struct {
	Success      bool
	Data         []byte
	ContentType  string
	ResponseTime float64
	Error        string
}

func tryServer(server, text, speed, format, voice string, cfg *Config) ServerResult {
	query := url.Values{}
	query.Set("text", text)
	query.Set("speed", speed)
	if voice != "" {
		query.Set("all", voice)
	}
	if format != "" {
		query.Set("format", format)
	}

	requestURL := fmt.Sprintf("http://%s/api?%s", server, query.Encode())

	client := &http.Client{
		Timeout: time.Duration(cfg.Timeout) * time.Second,
	}

	req, err := http.NewRequest("GET", requestURL, nil)
	if err != nil {
		return ServerResult{Success: false, Error: "创建请求失败: " + err.Error()}
	}
	req.Header.Set("User-Agent", cfg.UserAgent)

	start := time.Now()
	resp, err := client.Do(req)
	responseTime := float64(time.Since(start).Milliseconds())

	if err != nil {
		return ServerResult{
			Success:      false,
			Error:        "连接错误: " + err.Error(),
			ResponseTime: responseTime,
		}
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return ServerResult{
			Success:      false,
			Error:        fmt.Sprintf("HTTP %d", resp.StatusCode),
			ResponseTime: responseTime,
		}
	}

	// 读取响应体
	buf := make([]byte, 0, 1024*1024)
	tmp := make([]byte, 32*1024)
	for {
		n, readErr := resp.Body.Read(tmp)
		if n > 0 {
			buf = append(buf, tmp[:n]...)
		}
		if readErr != nil {
			break
		}
	}

	if len(buf) == 0 {
		return ServerResult{
			Success:      false,
			Error:        "响应为空",
			ResponseTime: responseTime,
		}
	}

	contentType := resp.Header.Get("Content-Type")
	return ServerResult{
		Success:      true,
		Data:         buf,
		ContentType:  contentType,
		ResponseTime: responseTime,
	}
}

// ==================== 统计排序 ====================

type serverStatEntry struct {
	key  string
	stat ServerStat
}

func sortedStats(stats map[string]ServerStat) []serverStatEntry {
	entries := make([]serverStatEntry, 0, len(stats))
	for k, v := range stats {
		entries = append(entries, serverStatEntry{k, v})
	}
	sort.Slice(entries, func(i, j int) bool {
		return entries[i].key < entries[j].key
	})
	return entries
}
