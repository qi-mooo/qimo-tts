import { useRef, useState } from "react";
import {
  Activity,
  AlertCircle,
  CheckCircle2,
  Clock3,
  Cloud,
  MoreHorizontal,
  RefreshCw,
  Server,
  Trash2,
  XCircle,
  Zap,
} from "lucide-react";
import { toast } from "sonner";
import {
  AlertDialog,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
  AlertDialogCancel,
} from "@/components/ui/alert-dialog";
import { Switch } from "@/components/ui/switch";
import { Label } from "@/components/ui/label";
import { Button } from "@/components/ui/button";
import { Badge } from "@/components/ui/badge";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import { Skeleton } from "@/components/ui/skeleton";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import type { StatusState } from "@/hooks/use-status";
import type { RequestEvent } from "@/lib/api";
import { cn } from "@/lib/utils";
import { NodeItem, StatusStat } from "./monitor-parts";

export function Monitor({ state }: { state: StatusState }) {
  const { status, error, refreshing, refresh, automatic, setAutomatic } = state;
  const [busy, setBusy] = useState(false);
  const [pending, setPending] = useState<{
    query: string;
    title: string;
    description: string;
  } | null>(null);
  const [actionError, setActionError] = useState("");
  const manageButton = useRef<HTMLButtonElement>(null);
  const operation = useRef(false);
  const actions = [
    {
      query: "clean_corrupted=1",
      title: "清理损坏缓存",
      description: "检查缓存中的音频并删除损坏条目，正常音频会保留。",
      cache: true,
    },
    {
      query: "clear=1",
      title: "清空请求记录",
      description:
        "清除最近请求、成功和错误记录。节点累计统计保持不变，已清除记录无法恢复。",
      cache: false,
    },
    {
      query: "clear_cache=1",
      title: "清空全部缓存",
      description:
        "删除网关的全部音频缓存。后续请求需要重新合成，已删除缓存无法恢复。",
      cache: true,
    },
  ];
  const events = [
    ...(status?.errors ?? []).map((item) => ({
      ...item,
      kind: "error" as const,
      message: item.error || "请求失败",
    })),
    ...(status?.successes ?? []).map((item) => ({
      ...item,
      kind: "success" as const,
      message: `请求成功${item.responseTime ? ` · ${Math.round(item.responseTime)} ms` : ""}`,
    })),
  ]
    .sort((a, b) => {
      const age = (time: string) => {
        const seconds = (value: string) =>
          value.split(":").reduce((sum, part) => sum * 60 + Number(part), 0);
        return (
          (seconds(status?.timestamp ?? "00:00:00") - seconds(time) + 86400) %
          86400
        );
      };
      return age(a.time) - age(b.time);
    })
    .slice(0, 8);
  const nodes = Object.entries(status?.stats ?? {}).sort(
    (a, b) => b[1].weight - a[1].weight || a[0].localeCompare(b[0]),
  );
  const total = nodes.reduce(
    (sum, [, item]) => sum + item.success_count + item.error_count,
    0,
  );
  const successes = nodes.reduce(
    (sum, [, item]) => sum + item.success_count,
    0,
  );
  const runAction = async () => {
    if (!pending || operation.current) return;
    operation.current = true;
    setBusy(true);
    setActionError("");
    const request = new AbortController();
    const timeout = window.setTimeout(() => request.abort(), 45000);
    try {
      const response = await fetch(`/log?${pending.query}`, {
        headers: { Accept: "application/json" },
        signal: request.signal,
      });
      if (!response.ok)
        throw new Error((await response.text()).trim() || "操作失败，请重试。");
      const result = await response.json();
      toast.success(result.message);
      setPending(null);
      void refresh();
    } catch (caught) {
      setActionError(
        request.signal.aborted
          ? "请求超时，操作可能仍在服务端执行。请刷新状态核实后再重试。"
          : caught instanceof TypeError
            ? "连接失败，请检查网络。"
            : caught instanceof Error
              ? caught.message
              : "操作失败，请重试。",
      );
    } finally {
      window.clearTimeout(timeout);
      setBusy(false);
      operation.current = false;
    }
  };

  return (
    <>
      <div className="mb-8 flex flex-col justify-between gap-5 md:flex-row md:items-end">
        <div>
          <p className="section-label mb-2">MONITORING</p>
          <h1 className="page-title">运行面板</h1>
          <p className="mt-3 text-muted-foreground">
            监看节点、缓存与请求记录，及时了解网关运行情况。
          </p>
        </div>
        <div className="flex flex-wrap gap-2">
          <Button
            variant="outline"
            size="sm"
            onClick={() => void refresh()}
            disabled={refreshing}
          >
            <RefreshCw className={cn(refreshing && "animate-spin")} />
            刷新状态
          </Button>
          <DropdownMenu>
            <DropdownMenuTrigger asChild>
              <Button
                ref={manageButton}
                variant="outline"
                size="sm"
                disabled={busy}
              >
                <MoreHorizontal />
                维护操作
              </Button>
            </DropdownMenuTrigger>
            <DropdownMenuContent align="end">
              {actions.map((action, index) => (
                <DropdownMenuItem
                  key={action.query}
                  disabled={
                    !status ||
                    !!error ||
                    (action.cache && !status.cache.enabled)
                  }
                  className={
                    index > 0 ? "text-destructive focus:text-destructive" : ""
                  }
                  onSelect={() => {
                    setActionError("");
                    setPending(action);
                  }}
                >
                  <Trash2 />
                  {action.title}
                </DropdownMenuItem>
              ))}
            </DropdownMenuContent>
          </DropdownMenu>
        </div>
      </div>
      <div className="mb-5 flex flex-wrap items-center justify-between gap-3 text-xs text-muted-foreground">
        <span>
          {status ? `最后更新 ${status.timestamp}` : "等待首次状态数据"}
          {error && status ? " · 当前显示上次成功获取的数据" : ""}
        </span>
        <div className="flex items-center gap-2">
          <Switch
            id="auto-refresh"
            checked={automatic}
            onCheckedChange={setAutomatic}
          />
          <Label
            htmlFor="auto-refresh"
            className="text-xs text-muted-foreground"
          >
            每 5 秒自动刷新
          </Label>
        </div>
      </div>
      <AlertDialog
        open={!!pending}
        onOpenChange={(open) => {
          if (!open && !busy) setPending(null);
        }}
      >
        <AlertDialogContent
          onCloseAutoFocus={(event) => {
            event.preventDefault();
            manageButton.current?.focus();
          }}
        >
          <AlertDialogHeader>
            <AlertDialogTitle>{pending?.title}？</AlertDialogTitle>
            <AlertDialogDescription className="leading-6">
              {pending?.description}
            </AlertDialogDescription>
          </AlertDialogHeader>
          {actionError && (
            <p role="alert" className="text-sm leading-6 text-destructive">
              {actionError}
            </p>
          )}
          <AlertDialogFooter>
            <AlertDialogCancel disabled={busy}>取消</AlertDialogCancel>
            <Button
              variant="destructive"
              disabled={busy}
              onClick={() => void runAction()}
            >
              {busy ? "正在执行…" : "确认执行"}
            </Button>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
      {error && (
        <div
          role="alert"
          className="mb-5 flex items-center justify-between gap-3 rounded-lg border border-destructive/20 bg-destructive/5 px-4 py-3 text-sm text-destructive"
        >
          <span className="flex items-center gap-2">
            <AlertCircle className="size-4" />
            {error}
          </span>
          <Button variant="ghost" size="sm" onClick={() => void refresh()}>
            重试
          </Button>
        </div>
      )}
      <div className="mb-6 grid gap-3 sm:grid-cols-2 xl:grid-cols-4">
        <StatusStat
          label="状态接口"
          value={error ? "连接失败" : status ? "已连接" : "连接中…"}
          icon={error ? XCircle : CheckCircle2}
          tone={error ? "bad" : status ? "good" : "default"}
          detail={status ? `最后更新 ${status.timestamp}` : "等待服务响应"}
        />
        <StatusStat
          label="后端请求尝试"
          value={status ? total.toLocaleString() : "—"}
          icon={Activity}
          detail="包含重试，不含缓存命中"
        />
        <StatusStat
          label="成功率"
          value={total ? `${Math.round((successes / total) * 100)}%` : "—"}
          icon={Zap}
          detail="按后端请求尝试统计"
        />
        <StatusStat
          label="缓存条目"
          value={status?.cache.total_keys ?? "—"}
          icon={Cloud}
          detail={status?.cache.formatted_size ?? "等待连接"}
        />
      </div>
      <div className="grid gap-4 xl:grid-cols-[1.35fr_.65fr]">
        <Card>
          <CardHeader className="pb-4">
            <CardTitle className="flex items-center gap-2">
              <Activity className="size-4 text-primary" />
              最近请求
            </CardTitle>
            <CardDescription>
              最近一次提交的文本摘要，不代表仍在处理中
            </CardDescription>
          </CardHeader>
          <CardContent>
            {status?.current ? (
              <div className="rounded-lg border bg-muted/45 p-4">
                <p className="break-words text-sm font-medium leading-6">
                  {status.current.text}
                </p>
                <div className="mt-3 flex gap-4 text-xs text-muted-foreground">
                  <span>速度 {status.current.speed}×</span>
                  <span>{status.current.time}</span>
                </div>
              </div>
            ) : (
              <Empty text={status ? "暂无请求记录" : "尚未获取请求数据"} />
            )}
          </CardContent>
        </Card>
        <Card>
          <CardHeader className="pb-4">
            <CardTitle className="flex items-center gap-2">
              <Cloud className="size-4 text-primary" />
              缓存状态
              <Badge
                className="ml-auto"
                variant={status?.cache.enabled ? "success" : "secondary"}
              >
                {!status
                  ? "待获取"
                  : status.cache.enabled
                    ? "已启用"
                    : "未启用"}
              </Badge>
            </CardTitle>
            <CardDescription>Redis 音频缓存使用情况</CardDescription>
          </CardHeader>
          <CardContent>
            {status?.cache.enabled ? (
              <div className="grid grid-cols-2 gap-3">
                <div className="rounded-lg bg-muted/55 p-3.5">
                  <p className="text-xs text-muted-foreground">缓存条目</p>
                  <p className="mt-1 text-xl font-semibold">
                    {status.cache.total_keys}
                  </p>
                </div>
                <div className="rounded-lg bg-muted/55 p-3.5">
                  <p className="text-xs text-muted-foreground">占用空间</p>
                  <p className="mt-1 text-xl font-semibold">
                    {status.cache.formatted_size}
                  </p>
                </div>
              </div>
            ) : (
              <div className="rounded-lg border border-border bg-muted/50 p-3.5 text-sm text-muted-foreground">
                {status
                  ? "缓存未启用，请求直接发送到后端。"
                  : "尚未获取缓存状态。"}
              </div>
            )}
          </CardContent>
        </Card>
      </div>
      <div className="mt-4 grid gap-4 xl:grid-cols-[1.05fr_.95fr]">
        <Card>
          <CardHeader className="pb-4">
            <CardTitle className="flex items-center gap-2">
              <Server className="size-4 text-primary" />
              后端节点池
            </CardTitle>
            <CardDescription>
              权重影响请求分配；成功率为历史统计，不代表实时健康检查
            </CardDescription>
          </CardHeader>
          <CardContent>
            {refreshing && !status ? (
              <div className="space-y-3">
                <Skeleton className="h-20 w-full" />
                <Skeleton className="h-20 w-full" />
              </div>
            ) : nodes.length ? (
              <div className="grid gap-2.5 sm:grid-cols-2">
                {nodes.map(([name, stat]) => (
                  <NodeItem key={name} name={name} stat={stat} />
                ))}
              </div>
            ) : (
              <Empty text={status ? "未配置后端节点" : "尚未获取节点数据"} />
            )}
          </CardContent>
        </Card>
        <Card>
          <CardHeader className="pb-4">
            <CardTitle className="flex items-center gap-2">
              <Clock3 className="size-4 text-primary" />
              最近活动
            </CardTitle>
            <CardDescription>最新的成功与错误请求</CardDescription>
          </CardHeader>
          <CardContent className="pt-0">
            {events.length ? (
              <div className="divide-y">
                {events.map((item, index) => (
                  <EventItem
                    key={`${item.time}-${item.server}-${index}`}
                    item={item}
                  />
                ))}
              </div>
            ) : (
              <Empty text={status ? "暂无请求记录" : "尚未获取请求记录"} />
            )}
          </CardContent>
        </Card>
      </div>
      <Card className="mt-4">
        <CardHeader className="pb-4">
          <CardTitle className="text-sm">系统策略</CardTitle>
        </CardHeader>
        <CardContent className="grid gap-3 text-sm sm:grid-cols-3">
          <Policy
            icon={<Zap />}
            title="权重调度"
            text="成功提高权重，失败降低权重，优先选择稳定节点。"
          />
          <Policy
            icon={<Cloud />}
            title="缓存命中"
            text="相同文本、声音、速度与格式会复用音频缓存。"
          />
          <Policy
            icon={<RefreshCw />}
            title="实时更新"
            text="状态每 5 秒自动刷新，也可手动获取最新数据。"
          />
        </CardContent>
      </Card>
    </>
  );
}
function Empty({ text }: { text: string }) {
  return (
    <div className="flex min-h-24 items-center justify-center text-sm text-muted-foreground">
      {text}
    </div>
  );
}
function Policy({
  icon,
  title,
  text,
}: {
  icon: React.ReactNode;
  title: string;
  text: string;
}) {
  return (
    <div className="rounded-lg bg-muted/55 p-3.5">
      <div className="mb-2 flex items-center gap-2 text-foreground/85">
        <span className="text-primary [&_svg]:size-3.5">{icon}</span>
        <p className="font-medium">{title}</p>
      </div>
      <p className="text-xs leading-5 text-muted-foreground">{text}</p>
    </div>
  );
}
function EventItem({
  item,
}: {
  item: RequestEvent & { kind: "error" | "success"; message: string };
}) {
  return (
    <div className="flex gap-3 py-3">
      <span
        className={cn(
          "mt-0.5 grid size-5 shrink-0 place-items-center rounded-full",
          item.kind === "success"
            ? "bg-accent text-primary"
            : "bg-destructive/10 text-destructive",
        )}
      >
        {item.kind === "success" ? (
          <CheckCircle2 className="size-3" />
        ) : (
          <XCircle className="size-3" />
        )}
      </span>
      <div className="min-w-0 flex-1">
        <div className="flex justify-between gap-2 text-xs">
          <span className="truncate font-medium">{item.server}</span>
          <span className="shrink-0 text-muted-foreground">{item.time}</span>
        </div>
        <p
          className={cn(
            "mt-1 break-words whitespace-pre-wrap text-xs leading-5",
            item.kind === "error"
              ? "text-destructive"
              : "text-muted-foreground",
          )}
        >
          {item.message}
        </p>
      </div>
    </div>
  );
}
