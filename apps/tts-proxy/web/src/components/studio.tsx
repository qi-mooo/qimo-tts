import { useEffect, useRef, useState, type FormEvent } from "react";
import {
  ArrowDownToLine,
  ArrowRight,
  AudioLines,
  Check,
  ChevronDown,
  CircleAlert,
  Copy,
  FileText,
  Headphones,
  Loader2,
  RotateCcw,
  SlidersHorizontal,
  Sparkles,
  Square,
  Trash2,
} from "lucide-react";
import { toast } from "sonner";
import { Button } from "@/components/ui/button";
import { Card } from "@/components/ui/card";
import { Label } from "@/components/ui/label";
import { Textarea } from "@/components/ui/textarea";
import { Slider } from "@/components/ui/slider";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import {
  Tooltip,
  TooltipContent,
  TooltipTrigger,
} from "@/components/ui/tooltip";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import {
  buildURL,
  copyText,
  formatSize,
  hasContent,
  loadDraft,
  samples,
  voices,
  type Draft,
} from "@/lib/api";
import { cn } from "@/lib/utils";
import { Waveform } from "@/components/shell";

type AudioResult = {
  url: string;
  draft: Draft;
  bytes: number;
  seconds: number;
  cached: boolean;
};

export function Studio() {
  const [draft, setDraft] = useState(loadDraft);
  const [result, setResult] = useState<AudioResult | null>(null);
  const [busy, setBusy] = useState(false);
  const [playing, setPlaying] = useState(false);
  const [error, setError] = useState("");
  const [storageFailed, setStorageFailed] = useState(false);
  const audio = useRef<HTMLAudioElement>(null);
  const textInput = useRef<HTMLTextAreaElement>(null);
  const controller = useRef<AbortController | null>(null);
  const generation = useRef(0);
  const count = draft.text.length;
  const valid = hasContent(draft.text);
  const selectedVoice =
    voices.find((voice) => voice.value === draft.voice) ?? voices[0];
  const changed = !!result && buildURL(draft) !== buildURL(result.draft);
  const set = <K extends keyof Draft>(key: K, value: Draft[K]) =>
    setDraft((current) => ({ ...current, [key]: value }));

  useEffect(() => {
    try {
      sessionStorage.setItem("qimo-draft", JSON.stringify(draft));
    } catch {
      setStorageFailed(true);
    }
  }, [draft]);
  useEffect(
    () => () => {
      controller.current?.abort("unmounted");
    },
    [],
  );
  useEffect(() => {
    if (!result) return;
    setPlaying(false);
    return () => URL.revokeObjectURL(result.url);
  }, [result]);

  async function generate(event?: FormEvent) {
    event?.preventDefault();
    if (controller.current) return;
    if (!valid) {
      setError("请输入至少一个文字或数字，标点符号无法单独合成。");
      textInput.current?.focus();
      return;
    }
    const snapshot = { ...draft };
    const token = ++generation.current;
    const request = new AbortController();
    controller.current = request;
    setBusy(true);
    setError("");
    audio.current?.pause();
    const started = performance.now();
    const timeout = window.setTimeout(() => request.abort("timeout"), 180000);
    try {
      const response = await fetch(buildURL(snapshot), {
        signal: request.signal,
      });
      if (!response.ok) {
        if (response.status === 502 || response.status === 503)
          throw new Error("语音节点暂时不可用，请稍后重试。");
        if (response.status === 414)
          throw new Error("文本超出服务允许的长度，请缩短文本后重试。");
        throw new Error(
          `生成失败（HTTP ${response.status}），请检查文本与服务状态后重试。`,
        );
      }
      if (!response.headers.get("Content-Type")?.startsWith("audio/"))
        throw new Error("服务返回的内容不是音频，请检查服务状态。");
      const blob = await response.blob();
      if (!blob.size) throw new Error("没有收到音频数据，请重试。");
      if (request.signal.aborted || token !== generation.current) return;
      setResult({
        url: URL.createObjectURL(blob),
        draft: snapshot,
        bytes: blob.size,
        seconds: (performance.now() - started) / 1000,
        cached: response.headers.get("X-Cache") === "HIT",
      });
      toast.success("语音已生成，可以试听或下载。");
    } catch (caught) {
      if (request.signal.reason === "timeout")
        setError("生成超时，请缩短文本或稍后重试。");
      else if (!request.signal.aborted)
        setError(
          caught instanceof TypeError
            ? "网络连接失败，请检查网络后重试。"
            : caught instanceof Error
              ? caught.message
              : "生成失败，请重试。",
        );
    } finally {
      window.clearTimeout(timeout);
      if (controller.current === request) {
        controller.current = null;
        setBusy(false);
      }
    }
  }
  async function copyAPI() {
    try {
      await copyText(location.origin + buildURL(draft));
      toast.success("API 地址已复制");
    } catch {
      toast.error("无法自动复制，请在 API 接入页手动复制。");
    }
  }
  function clearText() {
    const previous = draft.text;
    set("text", "");
    textInput.current?.focus();
    toast("文本已清空", {
      action: { label: "撤销", onClick: () => set("text", previous) },
    });
  }
  function insertSample(text: string) {
    const previous = draft.text;
    set("text", text);
    setError("");
    textInput.current?.focus();
    if (previous)
      toast("已载入示例", {
        action: { label: "撤销", onClick: () => set("text", previous) },
      });
  }

  return (
    <>
      <div className="mb-7 flex items-end justify-between gap-5 sm:mb-8">
        <div>
          <div className="section-label mb-2.5 flex items-center gap-2">
            <span className="h-px w-5 bg-primary" />
            VOICE STUDIO
          </div>
          <h1 className="page-title">
            让文字，有声有色<span className="text-primary">。</span>
          </h1>
          <p className="mt-3 leading-relaxed text-muted-foreground">
            写下想说的话，选一个好声音。剩下的，交给 Qimo。
          </p>
        </div>
        <div className="mb-1 hidden items-center gap-2 text-xs text-muted-foreground xl:flex">
          <span className="flex size-5 items-center justify-center rounded-full bg-accent text-[10px] font-semibold text-primary">
            1
          </span>
          编写文本
          <ArrowRight className="mx-1 size-3 text-muted-foreground" />
          <span className="flex size-5 items-center justify-center rounded-full border text-[10px]">
            2
          </span>
          调整声音
          <ArrowRight className="mx-1 size-3 text-muted-foreground" />
          <span className="flex size-5 items-center justify-center rounded-full border text-[10px]">
            3
          </span>
          试听下载
        </div>
      </div>

      <form
        onSubmit={generate}
        className="grid items-start gap-4 xl:grid-cols-[minmax(0,1fr)_320px] 2xl:grid-cols-[minmax(0,1fr)_350px]"
        onKeyDown={(event) => {
          if (
            (event.metaKey || event.ctrlKey) &&
            event.key === "Enter" &&
            !event.nativeEvent.isComposing
          ) {
            event.preventDefault();
            void generate();
          }
        }}
      >
        <Card className="gap-0 overflow-hidden py-0 shadow-xs xl:col-start-1 xl:row-start-1">
          <div className="flex min-h-16 items-center justify-between gap-2 border-b px-5 sm:px-6">
            <Label
              htmlFor="speech-text"
              className="gap-2 text-sm font-semibold"
            >
              <FileText className="size-4 text-muted-foreground" />
              文本内容
            </Label>
            <div className="flex items-center gap-1">
              <DropdownMenu>
                <DropdownMenuTrigger asChild>
                  <Button
                    type="button"
                    variant="ghost"
                    size="sm"
                    className="text-muted-foreground"
                  >
                    <Sparkles className="size-3.5" />
                    试试示例
                    <ChevronDown className="size-3" />
                  </Button>
                </DropdownMenuTrigger>
                <DropdownMenuContent align="end">
                  {samples.map((sample) => (
                    <DropdownMenuItem
                      key={sample.label}
                      onSelect={() => insertSample(sample.text)}
                    >
                      {sample.label}
                    </DropdownMenuItem>
                  ))}
                </DropdownMenuContent>
              </DropdownMenu>
              <Tooltip>
                <TooltipTrigger asChild>
                  <Button
                    type="button"
                    variant="ghost"
                    size="icon"
                    disabled={!draft.text}
                    aria-label="清空文本"
                    onClick={clearText}
                  >
                    <Trash2 className="size-4 text-muted-foreground" />
                  </Button>
                </TooltipTrigger>
                <TooltipContent>清空文本，可撤销</TooltipContent>
              </Tooltip>
            </div>
          </div>
          <Textarea
            ref={textInput}
            id="speech-text"
            value={draft.text}
            maxLength={5000}
            onChange={(event) => {
              set("text", event.target.value);
              if (error) setError("");
            }}
            placeholder={
              "在这里输入文字，让灵感被听见…\n\n一段故事、一句问候，或是你正在创作的内容。"
            }
            aria-describedby="text-hint text-count"
            aria-invalid={!!error && !valid}
            className="min-h-[290px] resize-y rounded-none border-0 px-5 py-6 text-base! leading-[1.9] shadow-none focus-visible:ring-2 focus-visible:ring-inset sm:px-6 xl:min-h-[300px]"
          />
          <div className="flex flex-wrap items-center justify-between gap-2 border-t border-dashed px-5 py-3 text-xs text-muted-foreground sm:px-6">
            <span id="text-hint">
              {storageFailed
                ? "当前浏览器无法保存草稿"
                : "草稿保留在当前浏览器标签页"}
            </span>
            <span
              id="text-count"
              className={cn(
                "tabular-nums",
                count >= 5000 && "text-destructive",
              )}
            >
              {count.toLocaleString()}{" "}
              <span className="text-muted-foreground">/ 5,000 字符</span>
            </span>
          </div>
        </Card>

        <Card className="gap-0 overflow-hidden py-0 shadow-xs xl:col-start-2 xl:row-span-3 xl:row-start-1">
          <div className="flex h-16 items-center justify-between border-b px-5">
            <h2 className="flex items-center gap-2 font-semibold">
              <SlidersHorizontal className="size-4 text-muted-foreground" />
              声音设置
            </h2>
            <Tooltip>
              <TooltipTrigger asChild>
                <Button
                  type="button"
                  variant="ghost"
                  size="icon"
                  aria-label="重置声音设置"
                  onClick={() => {
                    setDraft((current) => ({
                      ...current,
                      voice: voices[0].value,
                      speed: 1,
                      format: "mp3",
                    }));
                    toast("声音设置已重置");
                  }}
                >
                  <RotateCcw className="size-3.5 text-muted-foreground" />
                </Button>
              </TooltipTrigger>
              <TooltipContent>恢复默认声音、语速和格式</TooltipContent>
            </Tooltip>
          </div>
          <div className="space-y-6 p-5">
            <fieldset>
              <legend className="mb-3 text-xs font-medium text-muted-foreground">
                选择声音{" "}
                <span className="ml-1 text-muted-foreground">/ 普通话</span>
              </legend>
              <div className="grid grid-cols-2 gap-2">
                {voices.map((voice) => (
                  <label key={voice.value} className="relative cursor-pointer">
                    <input
                      type="radio"
                      name="voice"
                      value={voice.value}
                      checked={draft.voice === voice.value}
                      onChange={() => set("voice", voice.value)}
                      className="peer absolute inset-0 z-10 m-0 size-full cursor-pointer opacity-0"
                    />
                    <span
                      className={cn(
                        "flex min-h-[76px] items-center gap-2 rounded-lg border p-2.5 transition-colors peer-focus-visible:ring-2 peer-focus-visible:ring-ring",
                        draft.voice === voice.value
                          ? "border-primary/55 bg-accent/40"
                          : "hover:bg-muted/60",
                      )}
                    >
                      <span
                        className={cn(
                          "flex size-8 shrink-0 items-center justify-center rounded-full text-xs font-medium",
                          voice.tone,
                        )}
                      >
                        {voice.initial}
                      </span>
                      <span className="min-w-0">
                        <span className="flex items-center gap-1.5 text-[13px] font-medium">
                          {voice.name}
                          {draft.voice === voice.value && (
                            <Check className="size-3 text-primary" />
                          )}
                        </span>
                        <span className="mt-1 block text-[10px] leading-4 text-muted-foreground">
                          {voice.detail}
                        </span>
                      </span>
                    </span>
                  </label>
                ))}
              </div>
            </fieldset>
            <div className="border-t pt-5">
              <div className="mb-4 flex items-center justify-between">
                <Label
                  id="speed-label"
                  className="text-xs text-muted-foreground"
                >
                  语速
                </Label>
                <Select
                  value={String(draft.speed)}
                  onValueChange={(value) => set("speed", Number(value))}
                >
                  <SelectTrigger
                    aria-label="语速预设"
                    className="h-7! min-w-20 border-0 bg-muted px-2 text-xs shadow-none"
                  >
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    {Array.from(
                      new Set([0.5, 0.75, 1, 1.25, 1.5, 1.75, 2, draft.speed]),
                    )
                      .sort((a, b) => a - b)
                      .map((speed) => (
                        <SelectItem key={speed} value={String(speed)}>
                          {speed.toFixed(2)}×
                        </SelectItem>
                      ))}
                  </SelectContent>
                </Select>
              </div>
              <Slider
                aria-labelledby="speed-label"
                value={[draft.speed]}
                onValueChange={([value]) => set("speed", value)}
                min={0.5}
                max={2}
                step={0.05}
                className="py-2"
              />
              <div className="mt-2 flex justify-between text-[10px] text-muted-foreground">
                <span>0.5× 慢一些</span>
                <span>2.0× 快一些</span>
              </div>
            </div>
            <div className="border-t pt-5">
              <Label
                id="format-label"
                className="mb-3 text-xs text-muted-foreground"
              >
                导出格式
              </Label>
              <Tabs
                value={draft.format}
                onValueChange={(value) =>
                  set("format", value as Draft["format"])
                }
              >
                <TabsList
                  aria-labelledby="format-label"
                  className="grid h-10 w-full grid-cols-2"
                >
                  <TabsTrigger value="mp3">
                    MP3
                    <span className="ml-1 text-[10px] font-normal text-muted-foreground">
                      轻量
                    </span>
                  </TabsTrigger>
                  <TabsTrigger value="wav">
                    WAV
                    <span className="ml-1 text-[10px] font-normal text-muted-foreground">
                      未压缩
                    </span>
                  </TabsTrigger>
                </TabsList>
                <TabsContent
                  value="mp3"
                  className="mt-2.5 text-[11px] leading-5 text-muted-foreground"
                >
                  文件更小，适合分享、阅读器和日常播放。
                </TabsContent>
                <TabsContent
                  value="wav"
                  className="mt-2.5 text-[11px] leading-5 text-muted-foreground"
                >
                  PCM 音频，适合后期处理；音质取决于原始语音。
                </TabsContent>
              </Tabs>
            </div>
          </div>
          <div className="border-t bg-muted/35 px-5 py-3.5">
            <div className="flex items-center gap-2 text-xs text-muted-foreground">
              <Headphones className="size-3.5" />
              <span>{selectedVoice.name}</span>
              <span className="text-muted-foreground">/</span>
              <span>{draft.speed.toFixed(2)}×</span>
              <span className="text-muted-foreground">/</span>
              <span>{draft.format.toUpperCase()}</span>
            </div>
          </div>
        </Card>

        <div className="space-y-3 xl:col-start-1 xl:row-start-2">
          {error && (
            <div
              role="alert"
              className="flex gap-2 rounded-lg border border-destructive/20 bg-destructive/5 p-3 text-sm leading-6 text-destructive"
            >
              <CircleAlert className="mt-1 size-4 shrink-0" />
              <span>{error}</span>
            </div>
          )}
          <div className="flex flex-wrap items-center justify-between gap-3 rounded-xl border bg-card px-4 py-3.5 sm:px-5">
            <Button
              type="button"
              variant="ghost"
              disabled={!valid}
              onClick={copyAPI}
              className="text-muted-foreground"
            >
              <Copy className="size-3.5" />
              复制 API 地址
            </Button>
            <div className="flex items-center gap-3">
              <span className="hidden text-[10px] text-muted-foreground 2xl:inline">
                <kbd className="rounded border bg-muted px-1.5 py-1">
                  Ctrl / ⌘ ↵
                </kbd>
              </span>
              {busy ? (
                <Button
                  key="cancel"
                  type="button"
                  variant="outline"
                  className="h-11"
                  onClick={(event) => {
                    event.preventDefault();
                    generation.current += 1;
                    const request = controller.current;
                    controller.current = null;
                    request?.abort("user");
                    setBusy(false);
                    toast("已取消生成");
                  }}
                >
                  <Square className="size-3 fill-current" />
                  取消生成
                </Button>
              ) : (
                <Button
                  key="generate"
                  type="submit"
                  className="h-11 min-w-[144px] gap-2.5 px-5"
                  disabled={!valid}
                >
                  <AudioLines className="size-4" />
                  生成语音
                  <ArrowRight className="size-3.5" />
                </Button>
              )}
            </div>
          </div>
        </div>

        <Card
          aria-busy={busy}
          className="gap-0 overflow-hidden py-0 shadow-xs xl:col-start-1 xl:row-start-3"
        >
          <div className="flex items-center justify-between gap-2 px-5 pb-1 pt-5">
            <h2 className="text-sm font-semibold">试听与下载</h2>
            <span
              className="text-[11px] text-muted-foreground"
              aria-live="polite"
            >
              {busy
                ? "正在合成"
                : result
                  ? changed
                    ? "参数已修改，可重新生成"
                    : "已生成"
                  : "等待你的第一段声音"}
            </span>
          </div>
          {busy ? (
            <div
              role="status"
              className="flex min-h-32 items-center gap-4 px-5 py-6"
            >
              <div className="icon-box">
                <Loader2 className="size-5 animate-spin" />
              </div>
              <div>
                <p className="text-sm font-medium">正在把文字变成声音…</p>
                <p className="mt-1.5 text-xs text-muted-foreground">
                  较长的文本需要更多时间，你可以随时取消。
                </p>
              </div>
            </div>
          ) : !result ? (
            <div className="flex min-h-32 items-center justify-center gap-4 px-5 py-5">
              <Waveform className="hidden scale-75 text-primary/25 sm:flex" />
              <div>
                <p className="text-sm text-muted-foreground">
                  好声音，即将登场
                </p>
                <p className="mt-1.5 text-xs text-muted-foreground">
                  生成后在这里试听，并下载音频文件。
                </p>
              </div>
            </div>
          ) : (
            <div className="px-5 pb-5 pt-3">
              <div className="mb-3 flex flex-wrap items-center justify-between gap-3">
                <div className="flex items-center gap-3">
                  <span className="icon-box size-9">
                    <AudioLines
                      className={cn("size-4", playing && "animate-pulse")}
                    />
                  </span>
                  <div>
                    <p className="text-xs font-medium">
                      {voices.find((v) => v.value === result.draft.voice)?.name}{" "}
                      · {result.draft.speed.toFixed(2)}× ·{" "}
                      {result.draft.format.toUpperCase()}
                    </p>
                    <p className="mt-1 text-[11px] text-muted-foreground">
                      {formatSize(result.bytes)} · 耗时{" "}
                      {result.seconds.toFixed(1)} 秒
                      {result.cached && " · 来自缓存"}
                    </p>
                  </div>
                </div>
                <Button asChild type="button" variant="outline" size="sm">
                  <a
                    href={result.url}
                    download={`qimo-${result.draft.voice.replace("zh-CN-", "")}.${result.draft.format}`}
                  >
                    <ArrowDownToLine className="size-3.5" />
                    下载音频
                  </a>
                </Button>
              </div>
              <audio
                ref={audio}
                src={result.url}
                controls
                preload="metadata"
                aria-label="生成的语音"
                className="h-10 w-full"
                onPlay={() => setPlaying(true)}
                onPause={() => setPlaying(false)}
                onEnded={() => setPlaying(false)}
                onError={() =>
                  setError("浏览器无法播放此音频，可以下载后尝试其他播放器。")
                }
              />
            </div>
          )}
        </Card>
      </form>
      <div className="mt-5 flex flex-wrap items-center justify-between gap-3 text-xs text-muted-foreground">
        <span className="flex items-center gap-2">
          <span className="size-1 rounded-full bg-primary/60" />
          中文语音 · 6 种声音 · MP3 / WAV
        </span>
        <a
          href="/docs"
          className="inline-flex items-center gap-1.5 hover:text-primary"
        >
          把声音接入你的应用
          <ArrowRight className="size-3" />
        </a>
      </div>
    </>
  );
}
