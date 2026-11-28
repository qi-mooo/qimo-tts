package main

import (
	"context"
	"crypto/md5"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"sort"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
)

// AudioCache 使用 Redis 实现音频缓存
type AudioCache struct {
	client  *redis.Client
	config  *Config
	enabled bool
}

func NewAudioCache(cfg *Config) *AudioCache {
	ac := &AudioCache{
		config:  cfg,
		enabled: cfg.CacheEnabled,
	}

	if !cfg.CacheEnabled {
		return ac
	}

	opts := &redis.Options{
		Addr: fmt.Sprintf("%s:%d", cfg.RedisHost, cfg.RedisPort),
		DB:   cfg.RedisDatabase,
	}
	if cfg.RedisPassword != "" {
		opts.Password = cfg.RedisPassword
	}

	client := redis.NewClient(opts)

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		log.Printf("Redis连接失败: %v，缓存已禁用", err)
		ac.enabled = false
		return ac
	}

	ac.client = client
	ac.enabled = true

	// 启动定期清理
	go ac.startCleanupLoop()

	return ac
}

func (ac *AudioCache) IsEnabled() bool {
	return ac.enabled && ac.client != nil
}

func (ac *AudioCache) getCacheKey(text, speed, format, voice string) string {
	raw := fmt.Sprintf("%s_%s_%s_%s", text, speed, format, voice)
	hash := md5.Sum([]byte(raw))
	return fmt.Sprintf("%s%x", ac.config.CachePrefix, hash)
}

func isCachedAudioValid(cached CachedAudio) bool {
	if len(cached.Audio) == 0 {
		return false
	}
	if cached.Size > 0 && cached.Size != len(cached.Audio) {
		return false
	}
	if strings.TrimSpace(cached.Hash) == "" {
		return false
	}

	algorithm := strings.TrimSpace(cached.HashAlg)
	if algorithm == "" {
		algorithm = audioHashAlgorithm
	}
	if !strings.EqualFold(algorithm, audioHashAlgorithm) {
		return false
	}

	return strings.EqualFold(cached.Hash, computeAudioHash(cached.Audio))
}

func (ac *AudioCache) Get(text, speed, format, voice string) *CachedAudio {
	if !ac.IsEnabled() {
		return nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	key := ac.getCacheKey(text, speed, format, voice)
	data, err := ac.client.Get(ctx, key).Bytes()
	if err != nil {
		if err != redis.Nil {
			log.Printf("Redis读取失败: %v", err)
		}
		return nil
	}

	var cached CachedAudio
	if err := json.Unmarshal(data, &cached); err != nil {
		log.Printf("反序列化缓存失败: %v", err)
		// 删除损坏的缓存
		ac.client.Del(ctx, key)
		return nil
	}
	if !isCachedAudioValid(cached) {
		log.Printf("检测到损坏缓存，已删除: %s", key)
		ac.client.Del(ctx, key)
		return nil
	}

	// 刷新 TTL
	ac.client.Expire(ctx, key, time.Duration(ac.config.CacheTTL)*time.Second)
	return &cached
}

func (ac *AudioCache) Set(text, speed, format, voice string, audioData []byte, contentType string) bool {
	if !ac.IsEnabled() {
		return false
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	key := ac.getCacheKey(text, speed, format, voice)
	cached := CachedAudio{
		Audio:       audioData,
		ContentType: contentType,
		Size:        len(audioData),
		Created:     time.Now().Unix(),
		Format:      format,
		Voice:       voice,
		Hash:        computeAudioHash(audioData),
		HashAlg:     audioHashAlgorithm,
	}

	data, err := json.Marshal(cached)
	if err != nil {
		log.Printf("序列化缓存失败: %v", err)
		return false
	}

	err = ac.client.SetEx(ctx, key, data, time.Duration(ac.config.CacheTTL)*time.Second).Err()
	if err != nil {
		log.Printf("Redis写入失败: %v", err)
		return false
	}
	return true
}

func (ac *AudioCache) GetCacheStats() CacheStats {
	if !ac.IsEnabled() {
		return CacheStats{
			Enabled:       false,
			FormattedSize: "0 B",
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	pattern := ac.config.CachePrefix + "*"
	keys, err := ac.client.Keys(ctx, pattern).Result()
	if err != nil {
		log.Printf("获取缓存键失败: %v", err)
		return CacheStats{Enabled: true, FormattedSize: "0 B"}
	}

	var totalSize int64
	for _, key := range keys {
		data, err := ac.client.Get(ctx, key).Bytes()
		if err != nil {
			continue
		}
		var cached CachedAudio
		if err := json.Unmarshal(data, &cached); err == nil && isCachedAudioValid(cached) {
			totalSize += int64(cached.Size)
		}
	}

	return CacheStats{
		Enabled:       true,
		TotalKeys:     len(keys),
		TotalSize:     totalSize,
		FormattedSize: formatBytes(totalSize),
	}
}

func (ac *AudioCache) ClearCache() bool {
	if !ac.IsEnabled() {
		return false
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	pattern := ac.config.CachePrefix + "*"
	keys, err := ac.client.Keys(ctx, pattern).Result()
	if err != nil {
		log.Printf("获取缓存键失败: %v", err)
		return false
	}

	if len(keys) > 0 {
		return ac.client.Del(ctx, keys...).Err() == nil
	}
	return true
}

func (ac *AudioCache) CleanCorruptedCache() int {
	if !ac.IsEnabled() {
		return 0
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	pattern := ac.config.CachePrefix + "*"
	keys, err := ac.client.Keys(ctx, pattern).Result()
	if err != nil {
		return 0
	}

	deleted := 0
	cleanupKey := ac.config.CachePrefix + "last_cleanup"

	for _, key := range keys {
		if key == cleanupKey {
			continue
		}
		data, err := ac.client.Get(ctx, key).Bytes()
		if err != nil {
			continue
		}
		var cached CachedAudio
		if err := json.Unmarshal(data, &cached); err != nil || !isCachedAudioValid(cached) {
			ac.client.Del(ctx, key)
			deleted++
		}
	}
	return deleted
}

func (ac *AudioCache) startCleanupLoop() {
	ticker := time.NewTicker(time.Duration(ac.config.CacheCleanupInterval) * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		ac.performCleanup()
	}
}

type keyInfo struct {
	key     string
	size    int
	created int64
}

func (ac *AudioCache) performCleanup() {
	if !ac.IsEnabled() {
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	pattern := ac.config.CachePrefix + "*"
	cleanupKey := ac.config.CachePrefix + "last_cleanup"

	keys, err := ac.client.Keys(ctx, pattern).Result()
	if err != nil {
		return
	}

	var totalSize int64
	var infos []keyInfo

	for _, key := range keys {
		if key == cleanupKey {
			continue
		}
		data, err := ac.client.Get(ctx, key).Bytes()
		if err != nil {
			continue
		}
		var cached CachedAudio
		if err := json.Unmarshal(data, &cached); err == nil && isCachedAudioValid(cached) {
			totalSize += int64(cached.Size)
			infos = append(infos, keyInfo{key, cached.Size, cached.Created})
			continue
		}
		ac.client.Del(ctx, key)
	}

	maxSize := ac.config.MaxCacheSize
	if totalSize > maxSize {
		// 按创建时间排序（最旧的先删）
		sort.Slice(infos, func(i, j int) bool {
			return infos[i].created < infos[j].created
		})

		targetSize := int64(math.Round(float64(maxSize) * 0.8))
		var deletedSize int64

		for _, info := range infos {
			if (totalSize - deletedSize) <= targetSize {
				break
			}
			ac.client.Del(ctx, info.key)
			deletedSize += int64(info.size)
		}
	}

	ac.client.Set(ctx, cleanupKey, time.Now().Unix(), time.Duration(ac.config.CacheTTL)*time.Second)
}
