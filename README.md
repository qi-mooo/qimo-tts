# Qimo TTS

Qimo TTS 是一套自托管的中文 TTS 服务组合：

- `tts-qimo`：直接调用 Edge TTS 的节点服务，负责文本转音频
- `tts-proxy`：统一代理入口，负责负载均衡、故障转移、Redis 缓存、音频校验、首尾静音处理和运行监控

项目仓库：`https://github.com/qi-mooo/qimo-tts`

## 特性

- 单一 HTTP 入口，适合阅读器、播放器、脚本和服务端接入
- 多节点代理与故障转移，减少单点异常带来的影响
- Redis 音频缓存，支持重复请求直接命中
- 内置基于 React + shadcn/ui 的语音工作台、运行面板和 API 接入页
- 自带 Linux x86_64 构建脚本与 systemd 部署脚本

## 仓库结构

```text
.
├── apps
│   ├── tts-proxy
│   │   └── web                 # React / shadcn/ui 前端及内嵌产物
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
- FFmpeg（`tts-proxy` 使用它修剪音频首尾静音；Debian/Ubuntu 可运行 `apt install ffmpeg` 安装）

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
- `http://127.0.0.1:5111/segment`：不拆分文本的单段合成接口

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

- `http://127.0.0.1:8080/`：语音工作台 / 在线合成、试听与下载
- `http://127.0.0.1:8080/log`：运行面板
- `http://127.0.0.1:8080/docs`：API 接入与请求示例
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
- `ffmpeg_path`：`ffmpeg` 可执行文件路径，默认 `ffmpeg`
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

部署脚本会先在远端校验新二进制，再原子替换并重启服务；已有主机的 `config.json` 和 systemd 监听端口会保留，避免覆盖节点、缓存或端口配置。旧二进制会保存在 `/usr/local/bin/tts-proxy.previous-*`，新服务启动失败时自动回滚。

### 本地 Docker 重启脚本

```bash
./start.sh
```

`start.sh` 现在会转到 `scripts/restart-tts-qimo-docker.sh`，方便统一管理脚本入口。

## 开发与测试

### Web 页面

前端位于 `apps/tts-proxy/web`，使用 React、TypeScript、Vite、Tailwind CSS 和 shadcn/ui（Radix UI）。

```bash
cd apps/tts-proxy/web
npm ci
npm run dev
```

开发服务器将 `/api` 代理到本地 `:8080`。维护操作使用 `/log` 的 JSON 响应，Vite 同样会将这些请求转发给代理服务。

```bash
npm run build
```

构建产物位于 `web/dist`，随源码提交并通过 `go:embed` 嵌入程序；直接 `go run` / `go build` 和运行二进制不需要 Node.js。修改前端后请重新构建。Linux 构建脚本在有 npm 时自动重新构建页面，否则使用已提交的产物；Docker 构建始终生成最新前端。前端构建需 Node.js 22.12+。

工作台采用黑白灰 shadcn/ui 设计，支持浅色／深色外观、当前标签页草稿恢复、Ctrl / ⌘ + Enter 生成、取消请求、音频试听与下载。运行面板提供刷新暂停、错误提示与维护操作确认。

浏览器回归测试使用本地测试音频和模拟状态接口，不依赖真实 TTS 节点：

```bash
cd apps/tts-proxy/web
npx playwright install chromium
npm run build
npm run test:e2e
```

测试覆盖生成、取消、失败重试、下载内容、草稿恢复、维护确认、手机排版与无障碍检查。

GitHub Actions 在 push / pull request 时自动检查前端构建、浏览器回归测试、Go 静态检查和并发测试。

### Go 服务

分别验证两个 Go 服务：

```bash
(cd apps/tts-qimo && go test ./...)
(cd apps/tts-proxy && go test ./...)
```

重新编译 Linux x86_64 产物：

```bash
./scripts/build-all-linux-amd64.sh
```

## 说明

- `tts-qimo` 负责文本切分、语音合成与音频拼接；`tts-proxy` 请求节点 `/api` 的完整音频，校验后使用 FFmpeg 修剪首尾静音，修剪失败时保留原始音频
- 节点音频响应附带 `X-Audio-SHA256`，代理校验 hash 后才会返回音频，缓存命中时也会再次校验完整性
- 代理支持直接处理中文文本和 URL 编码文本
- 目前支持的输出格式是 `wav` 和 `mp3`
- 缓存命中时响应头包含 `X-Cache: HIT`
