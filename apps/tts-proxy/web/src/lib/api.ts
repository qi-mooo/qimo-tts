export type ServerStat = {
  weight: number;
  success_count: number;
  error_count: number;
  last_used: number;
};
export type RequestEvent = {
  server: string;
  time: string;
  responseTime: number;
  error?: string;
};
export type Status = {
  current: { text: string; speed: string; time: string } | null;
  errors: RequestEvent[] | null;
  successes: RequestEvent[] | null;
  stats: Record<string, ServerStat>;
  cache: {
    enabled: boolean;
    total_keys: number;
    total_size: number;
    formatted_size: string;
  };
  timestamp: string;
};
export const voices = [
  {
    value: "zh-CN-XiaoxiaoNeural",
    name: "晓晓",
    roman: "Xiaoxiao",
    detail: "女声 · 温暖明亮",
    initial: "晓",
    tone: "bg-muted text-foreground",
  },
  {
    value: "zh-CN-YunjianNeural",
    name: "云健",
    roman: "Yunjian",
    detail: "男声 · 浑厚有力",
    initial: "健",
    tone: "bg-muted text-foreground",
  },
  {
    value: "zh-CN-YunxiNeural",
    name: "云希",
    roman: "Yunxi",
    detail: "男声 · 阳光自然",
    initial: "希",
    tone: "bg-muted text-foreground",
  },
  {
    value: "zh-CN-XiaoyiNeural",
    name: "晓伊",
    roman: "Xiaoyi",
    detail: "女声 · 轻松亲切",
    initial: "伊",
    tone: "bg-muted text-foreground",
  },
  {
    value: "zh-CN-YunyangNeural",
    name: "云扬",
    roman: "Yunyang",
    detail: "男声 · 专业播报",
    initial: "扬",
    tone: "bg-muted text-foreground",
  },
  {
    value: "zh-CN-XiaochenNeural",
    name: "晓辰",
    roman: "Xiaochen",
    detail: "女声 · 柔和平静",
    initial: "辰",
    tone: "bg-muted text-foreground",
  },
];
export type Draft = {
  text: string;
  voice: string;
  speed: number;
  format: "mp3" | "wav";
};
export const defaultDraft: Draft = {
  text: "",
  voice: voices[0].value,
  speed: 1,
  format: "mp3",
};
export const samples = [
  {
    label: "日常问候",
    text: "你好，欢迎来到 Qimo TTS。\n\n每一段文字，都值得被好好听见。选一个喜欢的声音，让你的故事从这里开始。",
  },
  {
    label: "故事旁白",
    text: "午后的阳光穿过树叶，在窗台上落下细碎的光影。\n\n“要不要出去走走？”她放下手中的书，笑着问。\n\n风恰好吹来，翻过了新的一页。",
  },
  {
    label: "新闻播报",
    text: "欢迎收听今日简讯。\n\n随着语音技术的发展，越来越多的文字内容可以通过自然流畅的声音传递。无论是阅读、学习，还是日常创作，声音正在让信息变得更加触手可及。",
  },
];
export function buildURL(draft: Draft) {
  return (
    "/api?" +
    new URLSearchParams({
      text: draft.text.trim(),
      voice: draft.voice,
      format: draft.format,
      speed: String(draft.speed),
    })
  );
}
export function formatSize(bytes: number) {
  return bytes < 1024 * 1024
    ? `${(bytes / 1024).toFixed(1)} KB`
    : `${(bytes / 1024 / 1024).toFixed(2)} MB`;
}
export function hasContent(text: string) {
  return /[\p{L}\p{N}]/u.test(text);
}
export function loadDraft(): Draft {
  try {
    const saved = JSON.parse(sessionStorage.getItem("qimo-draft") || "{}");
    return {
      text: typeof saved.text === "string" ? saved.text.slice(0, 5000) : "",
      voice: voices.some((v) => v.value === saved.voice)
        ? saved.voice
        : defaultDraft.voice,
      speed:
        typeof saved.speed === "number" &&
        saved.speed >= 0.5 &&
        saved.speed <= 2
          ? saved.speed
          : 1,
      format: saved.format === "wav" ? "wav" : "mp3",
    };
  } catch {
    return { ...defaultDraft };
  }
}
export async function copyText(value: string) {
  if (navigator.clipboard && window.isSecureContext) {
    try {
      await navigator.clipboard.writeText(value);
      return;
    } catch {
      /* HTTP and denied clipboard permissions use the selection fallback. */
    }
  }
  const focused = document.activeElement as HTMLElement | null;
  const field = document.createElement("textarea");
  field.value = value;
  field.style.cssText = "position:fixed;left:-9999px;top:0;";
  document.body.append(field);
  field.select();
  const copied = document.execCommand("copy");
  field.remove();
  focused?.focus();
  if (!copied) throw new Error("请手动选择并复制内容。");
}
