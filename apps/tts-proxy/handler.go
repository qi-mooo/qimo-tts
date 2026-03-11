package main

import (
	"encoding/json"
	"fmt"
	"html/template"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const projectURL = "https://github.com/qi-mooo/qimo-tts"

// ==================== 使用说明页面 ====================

const usageHTML = `<!DOCTYPE html>
<html>
<head>
    <meta charset="utf-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Qimo TTS · Open Voice Gateway</title>
    <style>
        :root {
            --bg: #08111f;
            --bg-soft: #0f1b2d;
            --card: rgba(9, 18, 33, 0.78);
            --card-strong: rgba(12, 23, 42, 0.96);
            --line: rgba(255, 255, 255, 0.1);
            --line-strong: rgba(255, 255, 255, 0.16);
            --text: #f6f8fb;
            --muted: rgba(230, 237, 247, 0.72);
            --accent: #73e0c1;
            --accent-strong: #39c8a5;
            --warm: #f7b267;
            --warm-soft: rgba(247, 178, 103, 0.16);
            --teal-soft: rgba(115, 224, 193, 0.18);
            --shadow: 0 30px 80px rgba(0, 0, 0, 0.28);
            --mono: "IBM Plex Mono", "SFMono-Regular", "Menlo", monospace;
            --sans: "Inter", "Avenir Next", "PingFang SC", "Noto Sans SC", "Microsoft YaHei", sans-serif;
        }
        * { box-sizing: border-box; }
        body {
            margin: 0;
            min-height: 100vh;
            color: var(--text);
            font-family: var(--sans);
            background:
                radial-gradient(circle at top left, rgba(57, 200, 165, 0.18), transparent 28%),
                radial-gradient(circle at top right, rgba(247, 178, 103, 0.16), transparent 26%),
                linear-gradient(180deg, #0a1220 0%, #0b1424 44%, #09111f 100%);
        }
        a { color: inherit; text-decoration: none; }
        code {
            font-family: var(--mono);
            font-size: 13px;
            padding: 2px 6px;
            border-radius: 999px;
            background: rgba(255,255,255,0.08);
            color: #eef7ff;
        }
        .page {
            position: relative;
            overflow: hidden;
            padding: 28px 20px 56px;
        }
        .page::before,
        .page::after {
            content: "";
            position: absolute;
            border-radius: 999px;
            filter: blur(18px);
            opacity: 0.7;
            pointer-events: none;
        }
        .page::before {
            top: 72px;
            right: -64px;
            width: 260px;
            height: 260px;
            background: rgba(115, 224, 193, 0.16);
        }
        .page::after {
            bottom: 120px;
            left: -40px;
            width: 300px;
            height: 300px;
            background: rgba(247, 178, 103, 0.14);
        }
        .layout {
            position: relative;
            z-index: 1;
            max-width: 1220px;
            margin: 0 auto;
        }
        .masthead {
            display: flex;
            align-items: center;
            justify-content: space-between;
            gap: 16px;
            margin-bottom: 24px;
        }
        .brand {
            display: flex;
            align-items: center;
            gap: 14px;
        }
        .brand-mark {
            width: 46px;
            height: 46px;
            display: grid;
            place-items: center;
            border-radius: 16px;
            background: linear-gradient(135deg, rgba(115,224,193,0.32), rgba(57,200,165,0.14));
            border: 1px solid rgba(115,224,193,0.32);
            box-shadow: inset 0 1px 0 rgba(255,255,255,0.08);
            font-size: 18px;
        }
        .brand-copy small,
        .eyebrow,
        .section-label,
        .mini-label {
            display: block;
            letter-spacing: 0.22em;
            text-transform: uppercase;
            font-size: 11px;
            color: rgba(230, 237, 247, 0.56);
            font-weight: 700;
        }
        .brand-copy strong {
            display: block;
            font-size: 17px;
            margin-top: 5px;
        }
        .top-links {
            display: flex;
            gap: 12px;
            flex-wrap: wrap;
        }
        .top-link,
        .primary-btn,
        .secondary-btn,
        .ghost-btn,
        .studio-button,
        .studio-copy {
            display: inline-flex;
            align-items: center;
            justify-content: center;
            gap: 8px;
            border-radius: 999px;
            padding: 12px 18px;
            font-weight: 700;
            border: 1px solid transparent;
            transition: transform 0.18s ease, border-color 0.18s ease, background 0.18s ease;
            cursor: pointer;
        }
        .top-link:hover,
        .primary-btn:hover,
        .secondary-btn:hover,
        .ghost-btn:hover,
        .studio-button:hover,
        .studio-copy:hover {
            transform: translateY(-1px);
        }
        .top-link {
            background: rgba(255,255,255,0.05);
            border-color: rgba(255,255,255,0.08);
            color: var(--text);
        }
        .hero {
            display: grid;
            grid-template-columns: minmax(0, 1.15fr) minmax(340px, 0.85fr);
            gap: 20px;
            align-items: stretch;
            margin-bottom: 22px;
        }
        .hero-card,
        .studio-card,
        .section-card,
        .project-card {
            position: relative;
            overflow: hidden;
            border-radius: 28px;
            border: 1px solid var(--line);
            background: linear-gradient(180deg, rgba(14,24,40,0.94), rgba(10,19,33,0.88));
            box-shadow: var(--shadow);
        }
        .hero-card {
            padding: 34px;
        }
        .hero-card::after,
        .studio-card::after {
            content: "";
            position: absolute;
            inset: 0;
            background: linear-gradient(135deg, rgba(115,224,193,0.06), transparent 48%, rgba(247,178,103,0.06));
            pointer-events: none;
        }
        .status-row,
        .mini-grid,
        .feature-grid,
        .spec-grid,
        .example-grid,
        .info-grid {
            display: grid;
            gap: 14px;
        }
        .status-row {
            grid-template-columns: repeat(3, minmax(0, 1fr));
            margin-bottom: 24px;
        }
        .chip {
            padding: 14px 16px;
            border-radius: 18px;
            border: 1px solid rgba(255,255,255,0.08);
            background: rgba(255,255,255,0.04);
            color: var(--muted);
            font-size: 13px;
        }
        .chip strong {
            display: block;
            color: var(--text);
            font-size: 22px;
            margin-bottom: 5px;
        }
        h1 {
            margin: 10px 0 16px;
            font-size: clamp(36px, 5vw, 64px);
            line-height: 1.02;
            letter-spacing: -0.04em;
            max-width: 12ch;
        }
        .lead {
            max-width: 62ch;
            color: var(--muted);
            font-size: 17px;
            line-height: 1.75;
            margin: 0 0 22px;
        }
        .hero-note {
            margin: 0 0 20px;
            padding: 14px 16px;
            border-radius: 18px;
            background: rgba(115,224,193,0.08);
            border: 1px solid rgba(115,224,193,0.18);
            color: #dbfff6;
            line-height: 1.65;
        }
        .cta-row {
            display: flex;
            flex-wrap: wrap;
            gap: 12px;
            margin-bottom: 28px;
        }
        .primary-btn {
            background: linear-gradient(135deg, var(--accent), var(--accent-strong));
            color: #062118;
        }
        .secondary-btn {
            background: rgba(255,255,255,0.07);
            border-color: rgba(255,255,255,0.12);
            color: var(--text);
        }
        .ghost-btn {
            background: transparent;
            border-color: rgba(115,224,193,0.22);
            color: #dbfff6;
        }
        .feature-grid {
            grid-template-columns: repeat(3, minmax(0, 1fr));
        }
        .feature {
            padding: 18px;
            border-radius: 22px;
            background: rgba(255,255,255,0.035);
            border: 1px solid rgba(255,255,255,0.06);
        }
        .feature strong {
            display: block;
            font-size: 16px;
            margin: 8px 0 8px;
        }
        .feature p,
        .spec p,
        .example p,
        .info-card p,
        .project-card p,
        .studio-copy-text,
        .section-note {
            margin: 0;
            color: var(--muted);
            line-height: 1.7;
        }
        .studio-card {
            padding: 28px;
            background:
                radial-gradient(circle at top right, rgba(115,224,193,0.16), transparent 28%),
                linear-gradient(180deg, rgba(12,22,39,0.98), rgba(9,18,33,0.94));
        }
        .studio-head {
            display: flex;
            justify-content: space-between;
            align-items: flex-start;
            gap: 14px;
            margin-bottom: 20px;
        }
        .studio-head h2,
        .section-title {
            margin: 8px 0 10px;
            font-size: 28px;
        }
        .studio-badge {
            padding: 10px 12px;
            border-radius: 999px;
            background: rgba(247,178,103,0.12);
            border: 1px solid rgba(247,178,103,0.22);
            color: #ffd9af;
            font-size: 12px;
            font-weight: 700;
        }
        form { display: grid; gap: 14px; }
        .field label {
            display: block;
            margin-bottom: 8px;
            color: rgba(230,237,247,0.72);
            font-weight: 700;
        }
        textarea,
        input,
        select {
            width: 100%;
            border: 1px solid rgba(255,255,255,0.1);
            border-radius: 18px;
            background: rgba(255,255,255,0.04);
            color: var(--text);
            padding: 14px 16px;
            font: inherit;
            outline: none;
        }
        textarea {
            min-height: 138px;
            resize: vertical;
        }
        select option {
            color: #08111f;
        }
        textarea:focus,
        input:focus,
        select:focus {
            border-color: rgba(115,224,193,0.44);
            box-shadow: 0 0 0 4px rgba(115,224,193,0.08);
        }
        .field-row {
            display: grid;
            grid-template-columns: repeat(3, minmax(0, 1fr));
            gap: 12px;
        }
        .studio-actions {
            display: flex;
            flex-wrap: wrap;
            gap: 12px;
        }
        .studio-button {
            flex: 1 1 180px;
            background: linear-gradient(135deg, var(--accent), var(--accent-strong));
            color: #062118;
            border: 0;
        }
        .studio-copy {
            flex: 1 1 180px;
            background: rgba(255,255,255,0.06);
            border-color: rgba(255,255,255,0.1);
            color: var(--text);
        }
        .preview,
        .project-card {
            margin-top: 18px;
            padding: 18px;
            border-radius: 22px;
            background: rgba(255,255,255,0.04);
            border: 1px solid rgba(255,255,255,0.08);
        }
        .preview-label {
            color: rgba(230,237,247,0.72);
            font-size: 12px;
            font-weight: 700;
            letter-spacing: 0.18em;
            text-transform: uppercase;
            margin-bottom: 10px;
        }
        .preview code,
        .repo-link {
            display: block;
            padding: 14px 16px;
            border-radius: 18px;
            background: rgba(6, 13, 24, 0.68);
            border: 1px solid rgba(255,255,255,0.08);
            word-break: break-all;
            line-height: 1.7;
        }
        .preview-hint {
            margin-top: 10px;
            color: rgba(230,237,247,0.58);
            font-size: 13px;
            line-height: 1.6;
        }
        .section-grid {
            display: grid;
            gap: 20px;
            grid-template-columns: minmax(0, 1fr) minmax(0, 0.9fr);
        }
        .section-card {
            padding: 28px;
        }
        .section-head {
            display: flex;
            justify-content: space-between;
            gap: 18px;
            align-items: flex-start;
            margin-bottom: 18px;
        }
        .section-note {
            max-width: 34ch;
            font-size: 14px;
        }
        .spec-grid {
            grid-template-columns: repeat(2, minmax(0, 1fr));
        }
        .spec,
        .example,
        .info-card {
            padding: 18px;
            border-radius: 22px;
            background: rgba(255,255,255,0.035);
            border: 1px solid rgba(255,255,255,0.06);
        }
        .spec strong,
        .example strong,
        .info-card strong {
            display: block;
            margin-bottom: 10px;
            font-size: 16px;
        }
        .example-grid,
        .info-grid {
            grid-template-columns: 1fr;
        }
        .example code {
            display: block;
            margin-top: 10px;
            border-radius: 16px;
            padding: 12px 14px;
            white-space: pre-wrap;
        }
        .info-grid {
            margin-top: 16px;
        }
        .project-card h3 {
            margin: 8px 0 12px;
            font-size: 22px;
        }
        .repo-actions {
            display: flex;
            flex-wrap: wrap;
            gap: 10px;
            margin-top: 14px;
        }
        .footer-note {
            margin-top: 18px;
            color: rgba(230,237,247,0.58);
            font-size: 13px;
            line-height: 1.7;
        }
        @media (max-width: 1080px) {
            .hero,
            .section-grid {
                grid-template-columns: 1fr;
            }
            .feature-grid,
            .status-row,
            .spec-grid {
                grid-template-columns: repeat(2, minmax(0, 1fr));
            }
        }
        @media (max-width: 760px) {
            .page {
                padding: 18px 14px 42px;
            }
            .masthead,
            .section-head,
            .studio-head {
                flex-direction: column;
            }
            .feature-grid,
            .status-row,
            .field-row,
            .spec-grid {
                grid-template-columns: 1fr;
            }
            .hero-card,
            .studio-card,
            .section-card {
                padding: 22px;
                border-radius: 24px;
            }
            h1 {
                max-width: none;
                font-size: 34px;
            }
            .studio-actions .studio-button,
            .studio-actions .studio-copy {
                width: 100%;
            }
        }
    </style>
    <script>
        function normalizeText(value) {
            if (!value) {
                return value;
            }
            if (value.indexOf("%") === -1) {
                return value;
            }
            try {
                return decodeURIComponent(value);
            } catch (error) {
                return value;
            }
        }

        function buildQueryString() {
            var text = normalizeText(document.getElementById("demoText").value.trim());
            var voice = document.getElementById("demoVoice").value;
            var format = document.getElementById("demoFormat").value;
            var speed = document.getElementById("demoSpeed").value.trim() || "1.0";
            var params = new URLSearchParams();
            params.set("text", text);
            params.set("voice", voice);
            params.set("format", format);
            params.set("speed", speed);
            return params.toString();
        }

        function updatePreview() {
            var query = buildQueryString();
            var preview = "/api?" + query;
            document.getElementById("requestPreview").textContent = preview;
            document.getElementById("previewHint").textContent = window.location.origin + preview;
        }

        function openAudio(event) {
            event.preventDefault();
            window.open("/api?" + buildQueryString(), "_blank");
        }

        async function copyRequest() {
            var fullURL = window.location.origin + "/api?" + buildQueryString();
            try {
                await navigator.clipboard.writeText(fullURL);
                document.getElementById("previewHint").textContent = "已复制: " + fullURL;
            } catch (error) {
                window.prompt("复制请求 URL", fullURL);
            }
        }

        document.addEventListener("DOMContentLoaded", function() {
            ["demoText", "demoVoice", "demoFormat", "demoSpeed"].forEach(function(id) {
                var element = document.getElementById(id);
                element.addEventListener("input", updatePreview);
                element.addEventListener("change", updatePreview);
            });
            document.getElementById("playground").addEventListener("submit", openAudio);
            document.getElementById("copyRequest").addEventListener("click", copyRequest);
            updatePreview();
        });
    </script>
</head>
<body>
    <div class="page">
        <div class="layout">
            <header class="masthead">
                <div class="brand">
                    <div class="brand-mark">♫</div>
                    <div class="brand-copy">
                        <small>Open Source Voice Stack</small>
                        <strong>Qimo TTS Gateway</strong>
                    </div>
                </div>
                <div class="top-links">
                    <a class="top-link" href="/log">运行面板</a>
                    <a class="top-link" href="{{.ProjectURL}}" target="_blank" rel="noreferrer">项目地址</a>
                </div>
            </header>

            <section class="hero">
                <div class="hero-card">
                    <span class="eyebrow">Stable TTS Delivery</span>
                    <div class="status-row">
                        <div class="chip"><strong>{{.BackendCount}}</strong> 后端节点接入</div>
                        <div class="chip"><strong>{{if .CacheEnabled}}已启用{{else}}已关闭{{end}}</strong> Redis 音频缓存</div>
                        <div class="chip"><strong>{{.CacheTTLHours}}h</strong> 默认缓存时长</div>
                    </div>
                    <h1>把中文文本，稳定地变成可播放的语音流。</h1>
                    <p class="lead">Qimo TTS 将节点服务、代理层、缓存和运行面板组合成一套完整的语音网关。它适合听书、自动播报、播放器接入和批量文本转语音场景，用一个统一入口完成请求编排与容灾切换。</p>
                    <p class="hero-note">面向生产环境做过取舍：请求参数保持简洁，代理层自动处理 URL 编码文本，支持后端故障转移与缓存命中，同时保留可视化运行面板便于巡检。</p>
                    <div class="cta-row">
                        <a class="primary-btn" href="/api?text=你好，欢迎体验 Qimo TTS 语音网关&amp;voice=zh-CN-XiaoxiaoNeural&amp;format=wav">立即试听</a>
                        <a class="secondary-btn" href="/log">打开运行面板</a>
                        <a class="ghost-btn" href="{{.ProjectURL}}" target="_blank" rel="noreferrer">查看项目仓库</a>
                    </div>
                    <div class="feature-grid">
                        <div class="feature">
                            <span class="mini-label">Single Endpoint</span>
                            <strong>调用方只记住一个入口</strong>
                            <p>浏览器、脚本、播放器都直接请求 <code>/api</code>，不必感知底层节点数量和状态波动。</p>
                        </div>
                        <div class="feature">
                            <span class="mini-label">Failover</span>
                            <strong>节点异常自动切换</strong>
                            <p>代理先按权重挑选节点，失败后继续尝试其他后端，把服务波动隔离在网关后面。</p>
                        </div>
                        <div class="feature">
                            <span class="mini-label">Cache Layer</span>
                            <strong>热点音频可直接命中</strong>
                            <p>相同文本、音色、格式和速度会复用缓存结果，减少重复合成和等待时间。</p>
                        </div>
                    </div>
                </div>

                <aside class="studio-card">
                    <div class="studio-head">
                        <div>
                            <span class="eyebrow">Interactive Playground</span>
                            <h2>现场拼一个请求</h2>
                            <p class="studio-copy-text">这里更像产品演示台：你可以直接输入中文，或者粘贴已经 URL 编码的文本，代理会自动规整再发往后端。</p>
                        </div>
                        <div class="studio-badge">wav / mp3</div>
                    </div>
                    <form id="playground">
                        <div class="field">
                            <label for="demoText">text</label>
                            <textarea id="demoText" placeholder="输入中文文本，或粘贴 %E4%BD%A0%E5%A5%BD 这类编码文本">你好，欢迎使用 Qimo TTS，把内容直接转成能播放的音频流。</textarea>
                        </div>
                        <div class="field">
                            <label for="demoVoice">voice</label>
                            <select id="demoVoice">
                                <option value="zh-CN-XiaoxiaoNeural">zh-CN-XiaoxiaoNeural</option>
                                <option value="zh-CN-YunjianNeural">zh-CN-YunjianNeural</option>
                                <option value="zh-CN-YunxiNeural">zh-CN-YunxiNeural</option>
                                <option value="zh-CN-XiaoyiNeural">zh-CN-XiaoyiNeural</option>
                            </select>
                        </div>
                        <div class="field-row">
                            <div class="field">
                                <label for="demoFormat">format</label>
                                <select id="demoFormat">
                                    <option value="wav">wav</option>
                                    <option value="mp3">mp3</option>
                                </select>
                            </div>
                            <div class="field">
                                <label for="demoSpeed">speed</label>
                                <input id="demoSpeed" value="1.0" inputmode="decimal">
                            </div>
                            <div class="field">
                                <label>backend param</label>
                                <input value="all (mapped by proxy)" disabled>
                            </div>
                        </div>
                        <div class="studio-actions">
                            <button class="studio-button" type="submit">打开音频</button>
                            <button class="studio-copy" id="copyRequest" type="button">复制请求 URL</button>
                        </div>
                    </form>
                    <div class="preview">
                        <div class="preview-label">Generated Request</div>
                        <code id="requestPreview"></code>
                        <div class="preview-hint" id="previewHint"></div>
                    </div>
                    <div class="project-card">
                        <span class="eyebrow">Project Address</span>
                        <h3>项目仓库</h3>
                        <p>部署脚本、代理代码、节点服务和 systemd 配置都在同一个仓库内维护，便于直接构建与发布。</p>
                        <a class="repo-link" href="{{.ProjectURL}}" target="_blank" rel="noreferrer">{{.ProjectURL}}</a>
                        <div class="repo-actions">
                            <a class="secondary-btn" href="{{.ProjectURL}}" target="_blank" rel="noreferrer">GitHub 打开</a>
                        </div>
                    </div>
                </aside>
            </section>

            <section class="section-grid">
                <div class="section-card">
                    <div class="section-head">
                        <div>
                            <span class="section-label">API Contract</span>
                            <h2 class="section-title">足够简单，也足够清晰</h2>
                        </div>
                        <p class="section-note">面向调用方只暴露少量必要参数，尽量降低接入复杂度。</p>
                    </div>
                    <div class="spec-grid">
                        <div class="spec">
                            <strong>text</strong>
                            <p>必填。支持纯中文与 URL 编码文本；进入代理后会做规整和还原，减少上游兼容问题。</p>
                        </div>
                        <div class="spec">
                            <strong>voice</strong>
                            <p>可选。外部始终使用 <code>voice</code>，代理转发时映射为后端需要的 <code>all</code> 参数。</p>
                        </div>
                        <div class="spec">
                            <strong>format</strong>
                            <p>仅支持 <code>wav</code> 与 <code>mp3</code>，默认 <code>wav</code>，兼顾高保真与通用分发。</p>
                        </div>
                        <div class="spec">
                            <strong>speed</strong>
                            <p>默认 <code>1.0</code>。速度会参与缓存键生成，不同倍速会分别生成与缓存音频。</p>
                        </div>
                    </div>
                    <div class="info-grid">
                        <div class="info-card">
                            <strong>适合谁</strong>
                            <p>适合听书 App、阅读器插件、自动语音播报脚本，以及需要一个可自建 TTS 网关的服务端场景。</p>
                        </div>
                        <div class="info-card">
                            <strong>为什么更稳</strong>
                            <p>代理层统一做缓存、故障转移、权重统计和运行监控，调用方不再直接面对单节点风险。</p>
                        </div>
                    </div>
                </div>

                <div class="section-card">
                    <div class="section-head">
                        <div>
                            <span class="section-label">Quick Start</span>
                            <h2 class="section-title">马上接入</h2>
                        </div>
                        <p class="section-note">下面这些示例就能覆盖大多数浏览器和脚本调用方式。</p>
                    </div>
                    <div class="example-grid">
                        <div class="example">
                            <strong>浏览器直链</strong>
                            <p>适合快速试听或嵌入阅读器。</p>
                            <code>/api?text=你好世界&amp;voice=zh-CN-XiaoxiaoNeural&amp;format=wav</code>
                        </div>
                        <div class="example">
                            <strong>curl</strong>
                            <p>适合服务端脚本或批量任务接入。</p>
                            <code>curl -G "http://host:8080/api" --data-urlencode "text=中文内容也可以直接传" --data "voice=zh-CN-YunjianNeural" --data "format=mp3" --data "speed=1.1"</code>
                        </div>
                        <div class="example">
                            <strong>已编码文本</strong>
                            <p>适合来自 URL 或旧调用链的编码文本，无需手工再解码。</p>
                            <code>/api?text=%E4%BD%A0%E5%A5%BD&amp;voice=zh-CN-YunxiNeural</code>
                        </div>
                    </div>
                    <p class="footer-note">成功时直接返回音频流；缓存命中响应头会带 <code>X-Cache: HIT</code>，未命中则是 <code>X-Cache: MISS</code>。</p>
                </div>
            </section>
        </div>
    </div>
</body>
</html>`

var usageTmpl = template.Must(template.New("usage").Parse(usageHTML))

type usageData struct {
	BackendCount  int
	CacheEnabled  bool
	CacheTTLHours int
	ProjectURL    string
}

func showUsage(w http.ResponseWriter, cfg *Config) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	usageTmpl.Execute(w, usageData{
		BackendCount:  len(cfg.Backends),
		CacheEnabled:  cfg.CacheEnabled,
		CacheTTLHours: cfg.CacheTTL / 3600,
		ProjectURL:    projectURL,
	})
}

// ==================== 状态监控页面 ====================

const logHTML = `<!DOCTYPE html>
<html>
<head>
    <meta charset="utf-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>TTS Proxy Runtime Board</title>
    <style>
        :root {
            --bg: #eee6d9;
            --paper: rgba(255, 251, 244, 0.88);
            --paper-strong: #fffaf2;
            --ink: #191a1f;
            --muted: #616977;
            --line: rgba(25, 26, 31, 0.1);
            --teal: #0f766e;
            --green: #166534;
            --green-soft: rgba(22, 101, 52, 0.12);
            --orange: #c2410c;
            --orange-soft: rgba(194, 65, 12, 0.12);
            --danger: #b91c1c;
            --danger-soft: rgba(185, 28, 28, 0.1);
            --mono: "IBM Plex Mono", "SFMono-Regular", "Menlo", monospace;
            --sans: "Avenir Next", "PingFang SC", "Noto Sans SC", "Microsoft YaHei", sans-serif;
            --serif: "Iowan Old Style", "Songti SC", "STSong", serif;
        }
        * { box-sizing: border-box; }
        body {
            margin: 0;
            min-height: 100vh;
            color: var(--ink);
            background:
                radial-gradient(circle at top left, rgba(15, 118, 110, 0.16), transparent 28%),
                radial-gradient(circle at top right, rgba(194, 65, 12, 0.14), transparent 32%),
                linear-gradient(180deg, #f4eee5 0%, #ece3d6 100%);
            font-family: var(--sans);
        }
        .monitor-shell {
            padding: 20px;
        }
        .monitor-layout {
            max-width: 1260px;
            margin: 0 auto;
        }
        .board {
            position: relative;
            overflow: hidden;
            padding: 28px;
            border-radius: 30px;
            background:
                linear-gradient(135deg, rgba(16, 24, 35, 0.98), rgba(33, 40, 48, 0.96)),
                linear-gradient(180deg, rgba(15, 118, 110, 0.18), rgba(194, 65, 12, 0.14));
            box-shadow: 0 24px 72px rgba(16, 24, 35, 0.22);
            color: #fbf7ef;
        }
        .board::before,
        .board::after {
            content: "";
            position: absolute;
            border-radius: 999px;
            pointer-events: none;
        }
        .board::before {
            width: 260px;
            height: 260px;
            right: -80px;
            top: -90px;
            background: rgba(15, 118, 110, 0.14);
        }
        .board::after {
            width: 220px;
            height: 220px;
            left: -70px;
            bottom: -90px;
            background: rgba(194, 65, 12, 0.14);
        }
        .board-head {
            position: relative;
            z-index: 1;
            display: grid;
            grid-template-columns: minmax(0, 1fr) auto;
            gap: 22px;
            align-items: start;
        }
        .board-label {
            margin-bottom: 10px;
            color: rgba(251, 247, 239, 0.64);
            font-size: 12px;
            letter-spacing: 0.22em;
            text-transform: uppercase;
            font-weight: 700;
        }
        .board h1 {
            margin: 0 0 12px;
            font-family: var(--serif);
            font-size: clamp(36px, 5vw, 62px);
            line-height: 0.98;
            letter-spacing: -0.04em;
        }
        .board p {
            margin: 0;
            max-width: 720px;
            color: rgba(251, 247, 239, 0.78);
            line-height: 1.7;
            font-size: 16px;
        }
        .board-actions {
            display: flex;
            flex-wrap: wrap;
            justify-content: flex-end;
            gap: 10px;
        }
        .board-button,
        .board-link {
            appearance: none;
            border: 0;
            cursor: pointer;
            min-height: 46px;
            padding: 0 16px;
            border-radius: 16px;
            font: inherit;
            font-weight: 800;
            transition: transform 0.18s ease, opacity 0.18s ease;
        }
        .board-button {
            color: #fbf7ef;
            background: rgba(255, 255, 255, 0.08);
            border: 1px solid rgba(255, 255, 255, 0.1);
        }
        .board-button.danger {
            background: rgba(185, 28, 28, 0.18);
            border-color: rgba(248, 113, 113, 0.22);
        }
        .board-link {
            display: inline-flex;
            align-items: center;
            text-decoration: none;
            color: #17181c;
            background: linear-gradient(135deg, #f59e0b, #fb7185);
        }
        .board-button:hover,
        .board-link:hover {
            transform: translateY(-2px);
        }
        .board-button:disabled {
            opacity: 0.5;
            cursor: not-allowed;
            transform: none;
        }
        .board-foot {
            position: relative;
            z-index: 1;
            display: flex;
            flex-wrap: wrap;
            align-items: center;
            gap: 12px;
            margin-top: 18px;
            color: rgba(251, 247, 239, 0.84);
        }
        .heartbeat {
            width: 10px;
            height: 10px;
            border-radius: 50%;
            background: #4ade80;
            box-shadow: 0 0 0 0 rgba(74, 222, 128, 0.45);
            animation: beat 1.8s infinite;
        }
        .cleanup-note {
            padding: 8px 12px;
            border-radius: 999px;
            background: rgba(74, 222, 128, 0.12);
            color: #bbf7d0;
            font-size: 13px;
        }
        @keyframes beat {
            0% { box-shadow: 0 0 0 0 rgba(74, 222, 128, 0.45); }
            70% { box-shadow: 0 0 0 10px rgba(74, 222, 128, 0); }
            100% { box-shadow: 0 0 0 0 rgba(74, 222, 128, 0); }
        }
        .monitor-grid {
            display: grid;
            grid-template-columns: repeat(12, minmax(0, 1fr));
            gap: 18px;
            margin-top: 18px;
        }
        .panel {
            padding: 22px;
            border-radius: 24px;
            background: var(--paper);
            border: 1px solid var(--line);
            box-shadow: 0 12px 38px rgba(25, 26, 31, 0.08);
            backdrop-filter: blur(8px);
        }
        .panel.span-6 { grid-column: span 6; }
        .panel.span-12 { grid-column: span 12; }
        .panel-header {
            display: flex;
            justify-content: space-between;
            align-items: center;
            gap: 12px;
            margin-bottom: 16px;
        }
        .panel-label {
            margin: 0 0 6px;
            color: var(--muted);
            font-size: 12px;
            font-weight: 700;
            letter-spacing: 0.18em;
            text-transform: uppercase;
        }
        .panel-title {
            margin: 0;
            font-size: 24px;
            line-height: 1.1;
        }
        .panel-meta {
            color: var(--muted);
            font-size: 13px;
            text-align: right;
        }
        .request-card,
        .cache-card,
        .blank-card {
            padding: 18px;
            border-radius: 20px;
            border: 1px solid var(--line);
            background: var(--paper-strong);
        }
        .request-card {
            background: linear-gradient(135deg, rgba(15, 118, 110, 0.12), rgba(255, 255, 255, 0.88));
        }
        .cache-card {
            background: linear-gradient(135deg, rgba(194, 65, 12, 0.1), rgba(255, 255, 255, 0.88));
        }
        .blank-card {
            color: var(--muted);
            text-align: center;
            padding: 34px 18px;
        }
        .request-text {
            margin: 0 0 14px;
            font-size: 21px;
            line-height: 1.6;
            font-weight: 700;
            word-break: break-word;
        }
        .detail-grid {
            display: grid;
            grid-template-columns: repeat(2, minmax(0, 1fr));
            gap: 12px;
        }
        .detail {
            padding: 14px;
            border-radius: 16px;
            background: rgba(255, 255, 255, 0.72);
            border: 1px solid rgba(25, 26, 31, 0.08);
        }
        .detail span {
            display: block;
            margin-bottom: 6px;
            color: var(--muted);
            font-size: 12px;
            letter-spacing: 0.12em;
            text-transform: uppercase;
        }
        .detail strong {
            font-size: 18px;
        }
        .state-pill {
            display: inline-flex;
            align-items: center;
            gap: 8px;
            min-height: 34px;
            padding: 0 12px;
            border-radius: 999px;
            font-size: 13px;
            font-weight: 800;
        }
        .state-pill.on {
            color: var(--green);
            background: var(--green-soft);
        }
        .state-pill.off {
            color: var(--danger);
            background: var(--danger-soft);
        }
        .cache-grid {
            display: grid;
            grid-template-columns: repeat(2, minmax(0, 1fr));
            gap: 12px;
            margin-top: 14px;
        }
        .cache-stat {
            padding: 14px;
            border-radius: 16px;
            background: rgba(255, 255, 255, 0.74);
            border: 1px solid rgba(25, 26, 31, 0.08);
        }
        .cache-stat span {
            display: block;
            margin-bottom: 6px;
            color: var(--muted);
            font-size: 12px;
            text-transform: uppercase;
            letter-spacing: 0.12em;
        }
        .cache-stat strong {
            font-size: 18px;
        }
        .panel-note {
            margin: 14px 0 0;
            color: var(--muted);
            line-height: 1.65;
        }
        .server-grid {
            display: grid;
            grid-template-columns: repeat(auto-fit, minmax(240px, 1fr));
            gap: 14px;
        }
        .server-card {
            padding: 18px;
            border-radius: 20px;
            background: var(--paper-strong);
            border: 1px solid var(--line);
        }
        .server-head {
            display: flex;
            justify-content: space-between;
            gap: 12px;
            align-items: center;
            margin-bottom: 12px;
        }
        .server-name {
            margin: 0;
            font-size: 18px;
            font-weight: 800;
            word-break: break-word;
        }
        .server-weight {
            font-family: var(--mono);
            font-size: 12px;
            color: var(--teal);
            background: rgba(15, 118, 110, 0.1);
            padding: 6px 8px;
            border-radius: 999px;
        }
        .bar-track {
            height: 10px;
            border-radius: 999px;
            background: rgba(25, 26, 31, 0.08);
            overflow: hidden;
            margin-bottom: 12px;
        }
        .bar-fill {
            height: 100%;
            border-radius: 999px;
            background: linear-gradient(90deg, #0f766e, #f59e0b);
        }
        .server-stats {
            display: grid;
            grid-template-columns: repeat(3, minmax(0, 1fr));
            gap: 10px;
        }
        .server-stat {
            padding: 12px;
            border-radius: 16px;
            background: rgba(255, 255, 255, 0.76);
            border: 1px solid rgba(25, 26, 31, 0.08);
        }
        .server-stat span {
            display: block;
            margin-bottom: 6px;
            color: var(--muted);
            font-size: 11px;
            letter-spacing: 0.12em;
            text-transform: uppercase;
        }
        .server-stat strong {
            font-size: 17px;
        }
        .timeline {
            display: grid;
            gap: 12px;
        }
        .event {
            padding: 16px;
            border-radius: 18px;
            border: 1px solid var(--line);
            background: var(--paper-strong);
        }
        .event.error {
            background: linear-gradient(135deg, var(--danger-soft), rgba(255, 255, 255, 0.88));
        }
        .event.success {
            background: linear-gradient(135deg, var(--green-soft), rgba(255, 255, 255, 0.88));
        }
        .event-top {
            display: flex;
            justify-content: space-between;
            gap: 12px;
            align-items: center;
            margin-bottom: 10px;
        }
        .event-server {
            font-weight: 800;
            word-break: break-word;
        }
        .event-time {
            font-family: var(--mono);
            font-size: 12px;
            color: var(--muted);
        }
        .event-body {
            margin: 0 0 8px;
            line-height: 1.65;
            color: var(--ink);
            word-break: break-word;
        }
        .event-foot {
            color: var(--muted);
            font-size: 13px;
        }
        .count-pill {
            display: inline-flex;
            align-items: center;
            justify-content: center;
            min-width: 32px;
            height: 32px;
            padding: 0 10px;
            border-radius: 999px;
            font-weight: 800;
        }
        .count-pill.error {
            color: var(--danger);
            background: var(--danger-soft);
        }
        .count-pill.success {
            color: var(--green);
            background: var(--green-soft);
        }
        .updating {
            opacity: 0.5;
        }
        .fade-in {
            animation: rise 0.28s ease;
        }
        @keyframes rise {
            from { opacity: 0; transform: translateY(10px); }
            to { opacity: 1; transform: translateY(0); }
        }
        @media (max-width: 1100px) {
            .board-head {
                grid-template-columns: 1fr;
            }
            .board-actions {
                justify-content: flex-start;
            }
            .panel.span-6,
            .panel.span-12 {
                grid-column: span 12;
            }
        }
        @media (max-width: 720px) {
            .monitor-shell {
                padding: 14px;
            }
            .board,
            .panel {
                padding: 18px;
                border-radius: 22px;
            }
            .detail-grid,
            .cache-grid,
            .server-stats {
                grid-template-columns: 1fr;
            }
            .board-actions {
                flex-direction: column;
            }
            .board-button,
            .board-link {
                width: 100%;
                justify-content: center;
            }
        }
    </style>
    <script>
        var isRefreshing = false;

        function escapeHtml(text) {
            var div = document.createElement("div");
            div.textContent = text || "";
            return div.innerHTML;
        }

        function markUpdating(state) {
            ["currentRequest", "cacheStatus", "serverStats", "recentErrors", "recentSuccesses"].forEach(function(id) {
                var el = document.getElementById(id);
                if (!el) {
                    return;
                }
                if (state) {
                    el.classList.add("updating");
                } else {
                    el.classList.remove("updating");
                    el.classList.remove("fade-in");
                    void el.offsetWidth;
                    el.classList.add("fade-in");
                }
            });
        }

        function refreshData() {
            if (isRefreshing) {
                return;
            }
            isRefreshing = true;
            var refreshBtn = document.getElementById("refreshBtn");
            var originalText = refreshBtn.textContent;
            refreshBtn.textContent = "刷新中...";
            refreshBtn.disabled = true;
            markUpdating(true);

            fetch("/api/status")
                .then(function(response) {
                    if (!response.ok) {
                        throw new Error("HTTP " + response.status);
                    }
                    return response.json();
                })
                .then(function(data) {
                    updateCurrentRequest(data.current);
                    updateCacheStatus(data.cache);
                    updateServerStats(data.stats);
                    updateRecentErrors(data.errors);
                    updateRecentSuccesses(data.successes);
                    document.getElementById("lastUpdate").textContent = "最后更新 " + data.timestamp;
                    document.getElementById("lastUpdate").style.color = "#dcfce7";
                    markUpdating(false);
                })
                .catch(function() {
                    document.getElementById("lastUpdate").textContent = "刷新失败 " + new Date().toLocaleTimeString();
                    document.getElementById("lastUpdate").style.color = "#fecaca";
                    ["currentRequest", "cacheStatus", "serverStats", "recentErrors", "recentSuccesses"].forEach(function(id) {
                        var el = document.getElementById(id);
                        if (el) {
                            el.classList.remove("updating");
                        }
                    });
                })
                .finally(function() {
                    refreshBtn.textContent = originalText;
                    refreshBtn.disabled = false;
                    isRefreshing = false;
                });
        }

        function updateCurrentRequest(current) {
            var container = document.getElementById("currentRequest");
            if (!current) {
                container.innerHTML = '<div class="blank-card">当前没有活动请求。</div>';
                return;
            }
            container.innerHTML =
                '<div class="request-card">' +
                    '<p class="request-text">' + escapeHtml(current.text) + '</p>' +
                    '<div class="detail-grid">' +
                        '<div class="detail"><span>speed</span><strong>' + escapeHtml(current.speed) + 'x</strong></div>' +
                        '<div class="detail"><span>time</span><strong>' + escapeHtml(current.time) + '</strong></div>' +
                    '</div>' +
                '</div>';
        }

        function updateCacheStatus(cache) {
            var container = document.getElementById("cacheStatus");
            if (!cache || !cache.enabled) {
                container.innerHTML =
                    '<div class="cache-card">' +
                        '<div class="state-pill off">cache disabled</div>' +
                        '<p class="panel-note">缓存当前关闭，请求会直接打到后端节点，不会返回缓存命中结果。</p>' +
                    '</div>';
                return;
            }
            container.innerHTML =
                '<div class="cache-card">' +
                    '<div class="state-pill on">cache enabled</div>' +
                    '<div class="cache-grid">' +
                        '<div class="cache-stat"><span>entries</span><strong>' + cache.total_keys + '</strong></div>' +
                        '<div class="cache-stat"><span>size</span><strong>' + escapeHtml(cache.formatted_size) + '</strong></div>' +
                    '</div>' +
                    '<p class="panel-note">相同的 text + voice + format + speed 组合会优先从缓存返回。</p>' +
                '</div>';
        }

        function updateServerStats(stats) {
            var container = document.getElementById("serverStats");
            var entries = Object.entries(stats || {}).sort(function(a, b) {
                if (b[1].weight !== a[1].weight) {
                    return b[1].weight - a[1].weight;
                }
                return a[0].localeCompare(b[0]);
            });

            if (entries.length === 0) {
                container.innerHTML = '<div class="blank-card">当前还没有后端统计数据。</div>';
                return;
            }

            var html = '<div class="server-grid">';
            entries.forEach(function(entry) {
                var server = entry[0];
                var stat = entry[1];
                var total = stat.success_count + stat.error_count;
                var successRate = total > 0 ? (Math.round((stat.success_count / total) * 1000) / 10) : 0;
                var weightPercent = Math.max(5, Math.round((stat.weight / 2) * 1000) / 10);
                html +=
                    '<div class="server-card">' +
                        '<div class="server-head">' +
                            '<h3 class="server-name">' + escapeHtml(server) + '</h3>' +
                            '<div class="server-weight">weight ' + (Math.round(stat.weight * 100) / 100).toFixed(2) + '</div>' +
                        '</div>' +
                        '<div class="bar-track"><div class="bar-fill" style="width:' + Math.min(weightPercent, 100) + '%"></div></div>' +
                        '<div class="server-stats">' +
                            '<div class="server-stat"><span>success</span><strong>' + stat.success_count + '</strong></div>' +
                            '<div class="server-stat"><span>error</span><strong>' + stat.error_count + '</strong></div>' +
                            '<div class="server-stat"><span>rate</span><strong>' + successRate + '%</strong></div>' +
                        '</div>' +
                    '</div>';
            });
            html += '</div>';
            container.innerHTML = html;
        }

        function updateRecentErrors(errors) {
            var container = document.getElementById("recentErrors");
            var title = document.getElementById("errorsTitle");
            title.innerHTML = '最近错误 <span class="count-pill error">' + ((errors && errors.length) || 0) + '</span>';

            if (!errors || errors.length === 0) {
                container.innerHTML = '<div class="blank-card">最近没有错误。</div>';
                return;
            }

            container.innerHTML = '<div class="timeline">' + errors.map(function(item) {
                var foot = '响应耗时 ' + item.responseTime + 'ms';
                return '' +
                    '<div class="event error">' +
                        '<div class="event-top">' +
                            '<div class="event-server">' + escapeHtml(item.server) + '</div>' +
                            '<div class="event-time">' + escapeHtml(item.time) + '</div>' +
                        '</div>' +
                        '<p class="event-body">' + escapeHtml(item.error) + '</p>' +
                        '<div class="event-foot">' + foot + '</div>' +
                    '</div>';
            }).join("") + '</div>';
        }

        function updateRecentSuccesses(successes) {
            var container = document.getElementById("recentSuccesses");
            var title = document.getElementById("successesTitle");
            title.innerHTML = '最近成功 <span class="count-pill success">' + ((successes && successes.length) || 0) + '</span>';

            if (!successes || successes.length === 0) {
                container.innerHTML = '<div class="blank-card">最近还没有成功记录。</div>';
                return;
            }

            container.innerHTML = '<div class="timeline">' + successes.map(function(item) {
                return '' +
                    '<div class="event success">' +
                        '<div class="event-top">' +
                            '<div class="event-server">' + escapeHtml(item.server) + '</div>' +
                            '<div class="event-time">' + escapeHtml(item.time) + '</div>' +
                        '</div>' +
                        '<p class="event-body">请求已成功返回音频。</p>' +
                        '<div class="event-foot">响应耗时 ' + item.responseTime + 'ms</div>' +
                    '</div>';
            }).join("") + '</div>';
        }

        function clearLog() {
            if (window.confirm("确定要清空状态记录吗？")) {
                window.location.href = "/log?clear=1";
            }
        }

        function clearCache() {
            if (window.confirm("确定要清空音频缓存吗？")) {
                window.location.href = "/log?clear_cache=1";
            }
        }

        function cleanCorrupted() {
            if (window.confirm("确定要清理损坏的缓存数据吗？")) {
                window.location.href = "/log?clean_corrupted=1";
            }
        }

        document.addEventListener("DOMContentLoaded", function() {
            document.getElementById("lastUpdate").textContent = "初始加载完成 " + new Date().toLocaleTimeString();
            document.getElementById("lastUpdate").style.color = "#dcfce7";
            setTimeout(function() {
                refreshData();
                setInterval(refreshData, 3000);
            }, 3000);
        });
    </script>
</head>
<body>
    <div class="monitor-shell">
        <div class="monitor-layout">
            <section class="board">
                <div class="board-head">
                    <div>
                        <div class="board-label">Runtime Board</div>
                        <h1>盯住请求、缓存和后端权重。</h1>
                        <p>这个页面只关注真实运行面。当前请求、音频缓存、节点成功率和最近错误都会持续刷新，不再保留旧版说明页的视觉结构。</p>
                    </div>
                    <div class="board-actions">
                        <button class="board-button" id="refreshBtn" onclick="refreshData()">立即刷新</button>
                        <button class="board-button danger" onclick="clearLog()">清空记录</button>
                        <button class="board-button danger" onclick="clearCache()">清空缓存</button>
                        <button class="board-button" onclick="cleanCorrupted()">清理损坏缓存</button>
                        <a class="board-link" href="/">返回首页</a>
                        <a class="board-link" href="{{.ProjectURL}}" target="_blank" rel="noreferrer">项目地址</a>
                    </div>
                </div>
                <div class="board-foot">
                    <span class="heartbeat"></span>
                    <span id="lastUpdate">正在初始化...</span>
                    {{if .CleanedCount}}<span class="cleanup-note">已清理 {{.CleanedCount}} 个损坏缓存</span>{{end}}
                </div>
            </section>

            <div class="monitor-grid">
                <section class="panel span-6">
                    <div class="panel-header">
                        <div>
                            <div class="panel-label">Live Request</div>
                            <h2 class="panel-title">当前请求</h2>
                        </div>
                        <div class="panel-meta">实时展示正在处理的文本片段和速度</div>
                    </div>
                    <div id="currentRequest">
                        {{if .Status.Current}}
                        <div class="request-card">
                            <p class="request-text">{{.Status.Current.Text}}</p>
                            <div class="detail-grid">
                                <div class="detail">
                                    <span>speed</span>
                                    <strong>{{.Status.Current.Speed}}x</strong>
                                </div>
                                <div class="detail">
                                    <span>time</span>
                                    <strong>{{.Status.Current.Time}}</strong>
                                </div>
                            </div>
                        </div>
                        {{else}}
                        <div class="blank-card">当前没有活动请求。</div>
                        {{end}}
                    </div>
                </section>

                <section class="panel span-6">
                    <div class="panel-header">
                        <div>
                            <div class="panel-label">Audio Cache</div>
                            <h2 class="panel-title">缓存状态</h2>
                        </div>
                        <div class="panel-meta">缓存条目数和体积每轮刷新都会同步</div>
                    </div>
                    <div id="cacheStatus">
                        <div class="cache-card">
                            {{if .CacheStats.Enabled}}
                            <div class="state-pill on">cache enabled</div>
                            <div class="cache-grid">
                                <div class="cache-stat">
                                    <span>entries</span>
                                    <strong>{{.CacheStats.TotalKeys}}</strong>
                                </div>
                                <div class="cache-stat">
                                    <span>size</span>
                                    <strong>{{.CacheStats.FormattedSize}}</strong>
                                </div>
                            </div>
                            <p class="panel-note">命中时会直接返回缓存音频，并在响应头里写入 <code>X-Cache: HIT</code>。</p>
                            {{else}}
                            <div class="state-pill off">cache disabled</div>
                            <p class="panel-note">缓存当前关闭，请求会直接打到后端节点。</p>
                            {{end}}
                        </div>
                    </div>
                </section>

                <section class="panel span-12">
                    <div class="panel-header">
                        <div>
                            <div class="panel-label">Backend Pool</div>
                            <h2 class="panel-title">服务器统计</h2>
                        </div>
                        <div class="panel-meta">权重上限 2.0，成功和失败会持续影响分配</div>
                    </div>
                    <div id="serverStats">
                        {{if .ServerStats}}
                        <div class="server-grid">
                            {{range .ServerStats}}
                            <div class="server-card">
                                <div class="server-head">
                                    <h3 class="server-name">{{.Key}}</h3>
                                    <div class="server-weight">weight {{printf "%.2f" .Stat.Weight}}</div>
                                </div>
                                <div class="bar-track">
                                    <div class="bar-fill" style="width:{{.WeightPercent}}%"></div>
                                </div>
                                <div class="server-stats">
                                    <div class="server-stat">
                                        <span>success</span>
                                        <strong>{{.Stat.SuccessCount}}</strong>
                                    </div>
                                    <div class="server-stat">
                                        <span>error</span>
                                        <strong>{{.Stat.ErrorCount}}</strong>
                                    </div>
                                    <div class="server-stat">
                                        <span>rate</span>
                                        <strong>{{.SuccessRate}}%</strong>
                                    </div>
                                </div>
                            </div>
                            {{end}}
                        </div>
                        {{else}}
                        <div class="blank-card">当前还没有后端统计数据。</div>
                        {{end}}
                    </div>
                </section>

                <section class="panel span-6">
                    <div class="panel-header">
                        <div>
                            <div class="panel-label">Recent Errors</div>
                            <h2 class="panel-title" id="errorsTitle">最近错误 <span class="count-pill error">{{len .Status.Errors}}</span></h2>
                        </div>
                        <div class="panel-meta">最近 3 条</div>
                    </div>
                    <div id="recentErrors">
                        {{if .Status.Errors}}
                        <div class="timeline">
                            {{range .RecentErrors}}
                            <div class="event error">
                                <div class="event-top">
                                    <div class="event-server">{{.Server}}</div>
                                    <div class="event-time">{{.Time}}</div>
                                </div>
                                <p class="event-body">{{.Error}}</p>
                                <div class="event-foot">响应耗时 {{.ResponseTime}}ms</div>
                            </div>
                            {{end}}
                        </div>
                        {{else}}
                        <div class="blank-card">最近没有错误。</div>
                        {{end}}
                    </div>
                </section>

                <section class="panel span-6">
                    <div class="panel-header">
                        <div>
                            <div class="panel-label">Recent Successes</div>
                            <h2 class="panel-title" id="successesTitle">最近成功 <span class="count-pill success">{{len .Status.Successes}}</span></h2>
                        </div>
                        <div class="panel-meta">最近 3 条</div>
                    </div>
                    <div id="recentSuccesses">
                        {{if .Status.Successes}}
                        <div class="timeline">
                            {{range .RecentSuccesses}}
                            <div class="event success">
                                <div class="event-top">
                                    <div class="event-server">{{.Server}}</div>
                                    <div class="event-time">{{.Time}}</div>
                                </div>
                                <p class="event-body">请求已成功返回音频。</p>
                                <div class="event-foot">响应耗时 {{.ResponseTime}}ms</div>
                            </div>
                            {{end}}
                        </div>
                        {{else}}
                        <div class="blank-card">最近还没有成功记录。</div>
                        {{end}}
                    </div>
                </section>
            </div>
        </div>
    </div>
</body>
</html>`

var logTmpl = template.Must(template.New("log").Parse(logHTML))

type serverStatDisplay struct {
	Key           string
	Stat          ServerStat
	SuccessRate   string
	WeightPercent string
}

type logData struct {
	Status          LogStatus
	CacheStats      CacheStats
	ServerStats     []serverStatDisplay
	RecentErrors    []ErrorInfo
	RecentSuccesses []SuccessInfo
	CleanedCount    int
	ProjectURL      string
}

func showLog(w http.ResponseWriter, logger *SimpleLogger, lb *LoadBalancer, cache *AudioCache, cleanedCount int) {
	status := logger.GetStatus()
	stats := lb.GetStats()
	cacheStats := cache.GetCacheStats()

	// 构建服务器统计显示数据
	var serverStats []serverStatDisplay
	for _, entry := range sortedStats(stats) {
		total := entry.stat.SuccessCount + entry.stat.ErrorCount
		successRate := 0.0
		if total > 0 {
			successRate = float64(entry.stat.SuccessCount) / float64(total) * 100
		}
		weightPercent := entry.stat.Weight / 2.0 * 100

		serverStats = append(serverStats, serverStatDisplay{
			Key:           entry.key,
			Stat:          entry.stat,
			SuccessRate:   fmt.Sprintf("%.1f", successRate),
			WeightPercent: fmt.Sprintf("%.1f", weightPercent),
		})
	}

	recentErrors := reverseErrors(status.Errors)
	recentErrors = sliceErrors(recentErrors, 3)

	recentSuccesses := reverseSuccesses(status.Successes)
	recentSuccesses = sliceSuccesses(recentSuccesses, 3)

	data := logData{
		Status:          status,
		CacheStats:      cacheStats,
		ServerStats:     serverStats,
		RecentErrors:    recentErrors,
		RecentSuccesses: recentSuccesses,
		CleanedCount:    cleanedCount,
		ProjectURL:      projectURL,
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	logTmpl.Execute(w, data)
}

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
	// CORS 和编码头
	withHeaders := func(h http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Access-Control-Allow-Origin", "*")
			h(w, r)
		}
	}

	// /log
	mux.HandleFunc("/log", withHeaders(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if q.Get("clear") == "1" {
			logger.Clear()
			http.Redirect(w, r, "/log", http.StatusFound)
			return
		}
		if q.Get("clear_cache") == "1" {
			cache.ClearCache()
			http.Redirect(w, r, "/log", http.StatusFound)
			return
		}
		cleanedStr := ""
		cleaned := 0
		if q.Get("clean_corrupted") == "1" {
			cleaned = cache.CleanCorruptedCache()
			cleanedStr = fmt.Sprintf("%d", cleaned)
			_ = cleanedStr
			http.Redirect(w, r, fmt.Sprintf("/log?cleaned=%d", cleaned), http.StatusFound)
			return
		}
		cleanedCount := 0
		if c := q.Get("cleaned"); c != "" {
			fmt.Sscanf(c, "%d", &cleanedCount)
		}
		showLog(w, logger, lb, cache, cleanedCount)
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
		case path == "/log" || action == "log":
			// 已由 /log 处理
		case path == "/api/status" || action == "status":
			handleAPIStatus(w, logger, lb, cache)
		case path == "/api" || action == "api" || r.URL.Query().Get("text") != "":
			handleTTS(w, r, cfg, logger, lb, cache)
		case path == "/" && len(r.URL.Query()) == 0:
			showUsage(w, cfg)
		default:
			if strings.HasPrefix(path, "/api") || strings.HasPrefix(path, "/log") {
				// 已由上面处理
				return
			}
			http.NotFound(w, r)
		}
	}))
}
