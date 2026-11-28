import { Component, type ReactNode } from "react";
import { createRoot } from "react-dom/client";
import { ThemeProvider } from "next-themes";
import { TooltipProvider } from "@/components/ui/tooltip";
import { Toaster } from "@/components/ui/sonner";
import { Shell, type Page } from "@/components/shell";
import { Studio } from "@/components/studio";
import { Monitor } from "@/components/monitor";
import { Docs } from "@/components/docs";
import { useStatus } from "@/hooks/use-status";
import "./index.css";

class ErrorBoundary extends Component<
  { children: ReactNode },
  { failed: boolean }
> {
  state = { failed: false };
  static getDerivedStateFromError() {
    return { failed: true };
  }
  render() {
    if (this.state.failed)
      return (
        <main className="mx-auto max-w-md px-6 py-24">
          <h1 className="page-title">页面暂时无法显示</h1>
          <p className="my-4 text-muted-foreground">
            请刷新页面重试，已保存的文本草稿会保留。
          </p>
          <a href={location.pathname} className="text-primary underline">
            重新加载
          </a>
        </main>
      );
    return this.props.children;
  }
}
function App() {
  const state = useStatus();
  const page: Page =
    location.pathname === "/log" ||
    new URLSearchParams(location.search).get("action") === "log"
      ? "monitor"
      : location.pathname === "/docs"
        ? "docs"
        : "studio";
  document.title = `${page === "monitor" ? "运行面板" : page === "docs" ? "API 接入" : "语音工作台"} · Qimo TTS`;
  return (
    <Shell page={page} state={state}>
      {page === "monitor" ? (
        <Monitor state={state} />
      ) : page === "docs" ? (
        <Docs />
      ) : (
        <Studio />
      )}
    </Shell>
  );
}
createRoot(document.getElementById("root")!).render(
  <ThemeProvider
    attribute="class"
    storageKey="qimo-theme"
    defaultTheme="system"
    enableSystem
    disableTransitionOnChange
  >
    <TooltipProvider delayDuration={250}>
      <ErrorBoundary>
        <App />
      </ErrorBoundary>
      <Toaster position="bottom-right" closeButton />
    </TooltipProvider>
  </ThemeProvider>,
);
