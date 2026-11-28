import {
  Activity,
  ArrowUpRight,
  AudioLines,
  BookOpen,
  ChevronRight,
  Github,
  Headphones,
  Moon,
  Sun,
} from "lucide-react";
import { useTheme } from "next-themes";
import { Button } from "@/components/ui/button";
import {
  Tooltip,
  TooltipContent,
  TooltipTrigger,
} from "@/components/ui/tooltip";
import type { StatusState } from "@/hooks/use-status";
import { cn } from "@/lib/utils";
import type { ReactNode } from "react";

export type Page = "studio" | "monitor" | "docs";
const navigation = [
  { id: "studio", href: "/", label: "语音工作台", icon: Headphones },
  { id: "monitor", href: "/log", label: "运行面板", icon: Activity },
  { id: "docs", href: "/docs", label: "API 接入", icon: BookOpen },
] as const;

export function ConnectionBadge({ state }: { state: StatusState }) {
  return (
    <span
      className={cn(
        "inline-flex items-center gap-2 rounded-full border px-2.5 py-1 text-xs",
        state.error
          ? "border-destructive/25 bg-destructive/5 text-destructive"
          : state.status
            ? "border-primary/15 bg-accent/60 text-primary"
            : "text-muted-foreground",
      )}
    >
      <span className="status-dot" />
      {state.error ? "状态连接中断" : state.status ? "网关已连接" : "连接中…"}
    </span>
  );
}

export function Waveform({
  active = false,
  className,
}: {
  active?: boolean;
  className?: string;
}) {
  return (
    <div
      className={cn(
        "flex h-10 items-center gap-[3px]",
        active && "wave-active",
        className,
      )}
      aria-hidden="true"
    >
      {[
        8, 12, 24, 16, 30, 38, 22, 14, 26, 18, 34, 24, 12, 22, 30, 16, 10, 20,
        28, 16, 22, 12, 8,
      ].map((height, i) => (
        <span
          key={i}
          className="wave-bar w-[3px] rounded-full bg-current"
          style={{ height, animationDelay: `${i * 63}ms` }}
        />
      ))}
    </div>
  );
}

export function Shell({
  page,
  state,
  children,
}: {
  page: Page;
  state: StatusState;
  children: ReactNode;
}) {
  const { resolvedTheme, setTheme } = useTheme();
  const title = navigation.find((item) => item.id === page)?.label;
  const links = (mobile = false) =>
    navigation.map((item) => (
      <a
        key={item.id}
        href={item.href}
        aria-current={page === item.id ? "page" : undefined}
        className={cn(
          "flex items-center gap-3 rounded-lg text-sm font-medium transition-colors",
          mobile
            ? "min-h-11 flex-1 justify-center px-2 text-xs sm:text-sm"
            : "min-h-11 px-3",
          page === item.id
            ? "bg-accent text-primary"
            : "text-muted-foreground hover:bg-muted hover:text-foreground",
        )}
      >
        <item.icon className="size-[18px] shrink-0" />
        {item.label}
        {!mobile && page === item.id && (
          <span className="ml-auto size-1.5 rounded-full bg-primary" />
        )}
      </a>
    ));
  return (
    <>
      <a
        href="#main-content"
        className="fixed left-3 top-3 z-50 -translate-y-24 rounded-md bg-primary px-4 py-3 text-primary-foreground focus:translate-y-0"
      >
        跳到主要内容
      </a>
      <aside className="fixed inset-y-0 left-0 z-30 hidden w-[224px] flex-col border-r bg-sidebar lg:flex">
        <a
          href="/"
          className="flex h-20 items-center gap-3 px-7"
          aria-label="Qimo TTS 首页"
        >
          <span className="flex size-9 items-center justify-center rounded-xl bg-primary text-primary-foreground">
            <AudioLines className="size-5" />
          </span>
          <span className="text-lg font-semibold tracking-tight">
            Qimo
            <span className="ml-1.5 font-normal text-muted-foreground">
              TTS
            </span>
          </span>
        </a>
        <div className="px-4 pt-7">
          <p className="section-label mb-3 px-3">工作空间</p>
          <nav aria-label="主导航" className="space-y-1.5">
            {links()}
          </nav>
        </div>
        <div className="mt-auto px-5 pb-6">
          <div className="mb-6 overflow-hidden rounded-xl border border-primary/10 bg-accent/35 px-4 py-5">
            <Waveform className="mb-4 text-primary/50" />
            <p className="text-sm font-medium leading-6">
              让每一段文字，
              <br />
              都值得被听见。
            </p>
            <p className="mt-2 text-xs text-muted-foreground">
              你的专属语音工作空间
            </p>
          </div>
          <a
            href="https://github.com/qi-mooo/qimo-tts"
            target="_blank"
            rel="noopener noreferrer"
            className="flex items-center gap-2 px-2 py-2 text-xs text-muted-foreground hover:text-foreground"
          >
            <Github className="size-4" />
            开源项目
            <ArrowUpRight className="ml-auto size-3.5" />
          </a>
        </div>
      </aside>
      <div className="lg:pl-[224px]">
        <header className="border-b bg-card/80">
          <div className="mx-auto flex h-16 max-w-[1400px] items-center justify-between gap-3 px-4 sm:px-8 xl:px-10">
            <div className="flex items-center gap-2 text-sm">
              <AudioLines className="mr-1 size-5 text-primary lg:hidden" />
              <span className="hidden text-muted-foreground sm:inline">
                Qimo TTS
              </span>
              <ChevronRight className="hidden size-3 text-muted-foreground sm:inline" />
              <span className="font-medium">{title}</span>
            </div>
            <div className="flex items-center gap-2 sm:gap-4">
              <ConnectionBadge state={state} />
              <span className="h-5 w-px bg-border" />
              <Tooltip>
                <TooltipTrigger asChild>
                  <Button
                    variant="ghost"
                    size="icon"
                    aria-label={
                      resolvedTheme === "dark" ? "切换浅色模式" : "切换深色模式"
                    }
                    onClick={() =>
                      setTheme(resolvedTheme === "dark" ? "light" : "dark")
                    }
                  >
                    {resolvedTheme === "dark" ? <Sun /> : <Moon />}
                  </Button>
                </TooltipTrigger>
                <TooltipContent>切换外观</TooltipContent>
              </Tooltip>
            </div>
          </div>
          <nav
            aria-label="移动端导航"
            className="flex gap-1 border-t p-2 lg:hidden"
          >
            {links(true)}
          </nav>
        </header>
        <main
          id="main-content"
          tabIndex={-1}
          className="page-enter mx-auto max-w-[1400px] px-4 py-7 outline-none sm:px-8 sm:py-9 xl:px-10"
        >
          {children}
        </main>
        <footer className="mx-auto flex max-w-[1400px] flex-wrap items-center justify-between gap-3 px-4 pb-7 pt-2 text-xs text-muted-foreground sm:px-8 xl:px-10">
          <span>
            Qimo TTS <span className="mx-2 text-muted-foreground/70">/</span>{" "}
            让文字拥有声音
          </span>
          <a
            href="https://github.com/qi-mooo/qimo-tts"
            target="_blank"
            rel="noopener noreferrer"
            className="inline-flex items-center gap-1.5 hover:text-primary"
          >
            开源，自由部署 <ArrowUpRight className="size-3" />
          </a>
        </footer>
      </div>
    </>
  );
}
