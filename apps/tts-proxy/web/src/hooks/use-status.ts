import { useCallback, useEffect, useRef, useState } from "react";
import type { Status } from "@/lib/api";

export function useStatus() {
  const [status, setStatus] = useState<Status | null>(null);
  const [refreshing, setRefreshing] = useState(false);
  const [error, setError] = useState("");
  const [automatic, setAutomatic] = useState(true);
  const controller = useRef<AbortController | null>(null);
  const refresh = useCallback(async () => {
    if (controller.current) return;
    const request = new AbortController();
    controller.current = request;
    setRefreshing(true);
    const timeout = window.setTimeout(() => request.abort("timeout"), 15000);
    try {
      const response = await fetch("/api/status", {
        cache: "no-store",
        signal: request.signal,
      });
      if (!response.ok) throw new Error("状态接口暂时不可用");
      const data: Status = await response.json();
      if (!data.stats || !data.cache || typeof data.timestamp !== "string")
        throw new Error("状态数据格式异常");
      setStatus(data);
      setError("");
    } catch {
      if (request.signal.reason !== "unmounted")
        setError("无法获取最新状态，请检查网络或稍后重试。");
    } finally {
      window.clearTimeout(timeout);
      if (controller.current === request) {
        controller.current = null;
        setRefreshing(false);
      }
    }
  }, []);
  useEffect(() => {
    void refresh();
    return () => {
      controller.current?.abort("unmounted");
      controller.current = null;
    };
  }, [refresh]);
  useEffect(() => {
    if (!automatic) return;
    const tick = () => {
      if (!document.hidden) void refresh();
    };
    const timer = window.setInterval(tick, 5000);
    document.addEventListener("visibilitychange", tick);
    return () => {
      window.clearInterval(timer);
      document.removeEventListener("visibilitychange", tick);
    };
  }, [refresh, automatic]);
  return { status, refreshing, error, automatic, setAutomatic, refresh };
}
export type StatusState = ReturnType<typeof useStatus>;
