# Qimo TTS

Qimo TTS 是一套自托管的中文 TTS 服务组合：

- `tts-qimo`：直接调用 Edge TTS 的节点服务，负责文本转音频
- `tts-proxy`：统一代理入口，负责负载均衡、故障转移、Redis 缓存和运行监控

项目仓库：`https://github.com/qi-mooo/qimo-tts`

## 特性

- 单一 HTTP 入口，适合阅读器、播放器、脚本和服务端接入
- 多节点代理与故障转移，减少单点异常带来的影响
- Redis 音频缓存，支持重复请求直接命中
- 内置宣传风格首页和运行面板，便于演示和巡检
- 自带 Linux x86_64 构建脚本与 systemd 部署脚本

## 仓库结构

```text
.
├── apps
│   ├── tts-proxy
│   └── tts-qimo
├── deploy
│   └── systemd
├── scripts
│   ├── build-all-linux-amd64.sh
│   ├── build-tts-proxy-linux-amd64.sh
│   ├── build-tts-qimo-linux-amd64.sh
│   ├── deploy-tts-proxy-systemd.sh
│   ├── deploy-tts-qimo-systemd.sh
│   └── restart-tts-qimo-docker.sh
├── docker-compose.yml
├── go.work
└── start.sh
```

## 环境要求

- Go `1.24+`（仓库根目录使用 `go.work`）
- Docker / Docker Compose（如果需要容器运行 `tts-qimo`）
- Redis（如果希望启用 `tts-proxy` 的缓存能力）

## 快速开始

### 1. 启动节点服务

如果你只想跑 `tts-qimo` 节点：

```bash
cp .env.example .env

docker compose up -d --build
```

默认会把宿主机 `5111` 端口映射到容器内 `5000`，访问：

- `http://127.0.0.1:5111/api`
- `http://127.0.0.1:5111/voices`
- `http://127.0.0.1:5111/healthz`

也可以直接本地运行：

```bash
cd apps/tts-qimo
go run .
```

### 2. 启动代理服务

代理默认监听 `:8080`，并读取 `apps/tts-proxy/config.json`：

```bash
cd apps/tts-proxy
go run . -addr :8080 -config config.json
```

启动后可访问：

- `http://127.0.0.1:8080/`：宣传首页 / 在线拼接请求
- `http://127.0.0.1:8080/log`：运行面板
- `http://127.0.0.1:8080/api/status`：状态 JSON
- `http://127.0.0.1:8080/healthz`：健康检查
- `http://127.0.0.1:8080/api`：代理 TTS 接口

## 构建

### 单独构建

```bash
./scripts/build-tts-qimo-linux-amd64.sh
./scripts/build-tts-proxy-linux-amd64.sh
```

### 一次构建全部

```bash
./scripts/build-all-linux-amd64.sh
```

构建产物：

```text
dist/tts-qimo/tts-qimo-linux-amd64
dist/tts-proxy/tts-proxy-linux-amd64
dist/tts-proxy/config.json
dist/tts-proxy/tts-proxy.service
```

## 配置说明

### `tts-qimo` 环境变量

可参考 `.env.example`：

- `PORT`：监听端口，默认 `5000`
- `MAX_CONCURRENCY`：最大并发数，默认 `10`
- `CACHE_SIZE_LIMIT_BYTES`：内存缓存上限，默认 `10485760`
- `CACHE_TIME_LIMIT_SECONDS`：缓存时长，默认 `1200`
- `CONNECT_TIMEOUT_SECONDS`：上游连接超时，默认 `10`
- `RECEIVE_TIMEOUT_SECONDS`：上游接收超时，默认 `60`
- `TTS_PROXY`：直接指定代理 URL
- `SOCKS5_PROXY_HOST` / `SOCKS5_PROXY_PORT` / `SOCKS5_PROXY_USERNAME` / `SOCKS5_PROXY_PASSWORD`：按字段拼出 SOCKS5 代理

### `tts-proxy` 配置文件

文件路径：`apps/tts-proxy/config.json`

常用配置项：

- `backends`：节点地址列表，例如 `127.0.0.1:5111`
- `timeout`：后端请求超时秒数
- `cache_enabled`：是否启用 Redis 缓存
- `redis_host` / `redis_port` / `redis_password` / `redis_database`：Redis 连接配置
- `cache_ttl`：缓存秒数
- `stats_file`：节点统计文件路径

## API 示例

### 通过代理访问

```bash
curl -G "http://127.0.0.1:8080/api" \
  --data-urlencode "text=你好，欢迎使用 Qimo TTS" \
  --data "voice=zh-CN-XiaoxiaoNeural" \
  --data "format=mp3" \
  --data "speed=1.0" \
  -o sample.mp3
```

### 直接访问节点

```bash
curl -G "http://127.0.0.1:5111/api" \
  --data-urlencode "text=你好，欢迎使用节点服务" \
  --data "voice=zh-CN-YunjianNeural" \
  --data "format=wav" \
  -o sample.wav
```

## 部署

### 部署 `tts-qimo` 到 systemd

先构建：

```bash
./scripts/build-tts-qimo-linux-amd64.sh
```

再部署到目标主机：

```bash
./scripts/deploy-tts-qimo-systemd.sh 64.118.140.14 64.118.152.23
```

### 部署 `tts-proxy` 到 systemd

先构建：

```bash
./scripts/build-tts-proxy-linux-amd64.sh
```

再部署到目标主机：

```bash
./scripts/deploy-tts-proxy-systemd.sh 1.2.3.4
```

### 本地 Docker 重启脚本

```bash
./start.sh
```

`start.sh` 现在会转到 `scripts/restart-tts-qimo-docker.sh`，方便统一管理脚本入口。

## 开发与测试

分别验证两个 Go 服务：

```bash
cd apps/tts-qimo && go test ./...
cd apps/tts-proxy && go test ./...
```

重新编译 Linux x86_64 产物：

```bash
./scripts/build-all-linux-amd64.sh
```

## 说明

- `tts-proxy` 对外使用 `voice` 参数，转发到后端时映射为节点侧的 `all`
- 代理支持直接处理中文文本和 URL 编码文本
- 目前支持的输出格式是 `wav` 和 `mp3`
- 缓存命中时响应头包含 `X-Cache: HIT`
