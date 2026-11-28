import { Code2, Copy, ExternalLink, Terminal } from "lucide-react";
import { toast } from "sonner";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { copyText, loadDraft, voices } from "@/lib/api";

export function Docs() {
  const draft = loadDraft();
  const text = draft.text.trim() || "你好，欢迎使用 Qimo TTS";
  const shellQuote = (value: string) =>
    "'" + value.replaceAll("'", "'\\''") + "'";
  const curl = [
    `curl -f -G ${shellQuote(location.origin + "/api")}`,
    `  --data-urlencode ${shellQuote("text=" + text)}`,
    `  --data ${shellQuote("voice=" + draft.voice)}`,
    `  --data ${shellQuote("format=" + draft.format)}`,
    `  --data ${shellQuote("speed=" + draft.speed)}`,
    `  -o speech.${draft.format}`,
  ].join(" \\\n");
  const javascript = `const params = new URLSearchParams(${JSON.stringify({ text, voice: draft.voice, format: draft.format, speed: String(draft.speed) }, null, 2)});\nconst response = await fetch(${JSON.stringify(location.origin + "/api?")} + params);\nif (!response.ok) throw new Error(await response.text());\nconst audio = new Audio(URL.createObjectURL(await response.blob()));\n// 在用户点击事件中调用，以满足浏览器播放策略。\nawait audio.play();\n// 不再使用时：URL.revokeObjectURL(audio.src);`;
  async function copy(value: string) {
    try {
      await copyText(value);
      toast.success("示例已复制");
    } catch {
      toast.error("无法自动复制，请手动选择代码。");
    }
  }
  return (
    <>
      <div className="mb-8">
        <p className="section-label mb-2.5">BUILD WITH QIMO</p>
        <h1 className="page-title">把声音接入你的应用</h1>
        <p className="mt-3 text-muted-foreground">
          一个 HTTP 请求，让阅读器、播放器和脚本拥有声音。
        </p>
      </div>
      <div className="grid items-start gap-5 xl:grid-cols-[minmax(0,1fr)_300px]">
        <div className="min-w-0 space-y-5">
          <Card>
            <CardHeader>
              <CardTitle className="flex items-center gap-2 text-base">
                <Code2 className="size-4 text-primary" />
                语音合成接口
              </CardTitle>
            </CardHeader>
            <CardContent>
              <div className="mb-5 flex min-w-0 items-center gap-3 rounded-lg border bg-muted/50 p-3 font-mono text-xs">
                <span className="font-semibold text-primary">GET</span>
                <code className="break-all">{location.origin}/api</code>
              </div>
              <dl className="divide-y">
                {[
                  [
                    "text",
                    "必填",
                    "要合成的文本，至少包含一个文字或数字。通过 URLSearchParams 或 --data-urlencode 编码。",
                  ],
                  [
                    "voice",
                    "可选",
                    "指定 Edge TTS 声音；不传时，后端使用默认旁白／对话声音。",
                  ],
                  [
                    "format",
                    "可选",
                    "mp3 或 wav。接口默认 wav，工作台默认 mp3。",
                  ],
                  [
                    "speed",
                    "可选",
                    "语速倍数，默认 1.0，必须大于 0。工作台提供 0.5–2.0 倍。",
                  ],
                ].map(([name, requirement, description]) => (
                  <div
                    key={name}
                    className="grid gap-2 py-4 sm:grid-cols-[100px_1fr]"
                  >
                    <dt className="font-mono text-xs font-medium">
                      {name}
                      <span className="ml-2 font-sans text-[10px] font-normal text-muted-foreground">
                        {requirement}
                      </span>
                    </dt>
                    <dd className="text-xs leading-6 text-muted-foreground">
                      {description}
                    </dd>
                  </div>
                ))}
              </dl>
            </CardContent>
          </Card>
          <Card className="min-w-0">
            <CardHeader>
              <CardTitle className="flex items-center gap-2 text-base">
                <Terminal className="size-4 text-primary" />
                请求示例
              </CardTitle>
              <p className="text-xs leading-6 text-muted-foreground">
                使用当前工作台的文本与声音设置。返回音频二进制数据。
              </p>
            </CardHeader>
            <CardContent className="min-w-0">
              <Tabs defaultValue="curl">
                <TabsList>
                  <TabsTrigger value="curl">cURL</TabsTrigger>
                  <TabsTrigger value="js">JavaScript</TabsTrigger>
                </TabsList>
                {[
                  ["curl", curl],
                  ["js", javascript],
                ].map(([id, code]) => (
                  <TabsContent key={id} value={id} className="min-w-0 pt-2">
                    <div className="overflow-hidden rounded-lg border bg-muted/50">
                      <div className="flex justify-end border-b p-1.5">
                        <Button
                          variant="ghost"
                          size="sm"
                          onClick={() => void copy(code)}
                        >
                          <Copy className="size-3.5" />
                          复制示例
                        </Button>
                      </div>
                      <pre
                        className="max-h-[440px] overflow-auto whitespace-pre-wrap break-all p-4 font-mono text-xs leading-6"
                        tabIndex={0}
                        aria-label={`${id} 请求示例`}
                      >
                        <code>{code}</code>
                      </pre>
                    </div>
                  </TabsContent>
                ))}
              </Tabs>
            </CardContent>
          </Card>
        </div>
        <aside className="space-y-5">
          <Card>
            <CardHeader>
              <CardTitle className="text-sm">响应与状态</CardTitle>
            </CardHeader>
            <CardContent className="space-y-4">
              {[
                ["200", "audio/mpeg 或 audio/wav"],
                ["400", "文本缺失、内容无效或格式不支持"],
                ["502", "所有后端语音节点均不可用"],
              ].map(([code, meaning]) => (
                <div key={code}>
                  <p className="font-mono text-xs font-semibold">{code}</p>
                  <p className="mt-1 text-xs leading-5 text-muted-foreground">
                    {meaning}
                  </p>
                </div>
              ))}
              <p className="border-t pt-4 text-xs leading-6 text-muted-foreground">
                <code>X-Cache: HIT</code>{" "}
                表示音频来自缓存。相同文本、声音、格式和速度可复用结果。
              </p>
            </CardContent>
          </Card>
          <Card>
            <CardHeader>
              <CardTitle className="text-sm">声音标识</CardTitle>
            </CardHeader>
            <CardContent className="space-y-4">
              {voices.map((voice) => (
                <div key={voice.value}>
                  <p className="text-xs font-medium">
                    {voice.name}
                    <span className="ml-2 font-normal text-muted-foreground">
                      {voice.detail}
                    </span>
                  </p>
                  <code className="mt-1 block break-all text-[10px] text-muted-foreground">
                    {voice.value}
                  </code>
                </div>
              ))}
            </CardContent>
          </Card>
          <Button asChild variant="outline" className="w-full">
            <a
              href="https://github.com/qi-mooo/qimo-tts"
              target="_blank"
              rel="noopener noreferrer"
            >
              查看完整项目文档
              <ExternalLink className="size-3.5" />
            </a>
          </Button>
        </aside>
      </div>
    </>
  );
}
