import { Server } from "lucide-react";
import type { ServerStat } from "@/lib/api";
import { Badge } from "@/components/ui/badge";
import { cn } from "@/lib/utils";
export function NodeItem({ name, stat }: { name: string; stat: ServerStat }) {
  const total = stat.success_count + stat.error_count;
  const rate = total ? Math.round((stat.success_count / total) * 100) : 0;
  return (
    <div className="rounded-lg border p-3.5">
      <div className="mb-2.5 flex items-center justify-between gap-2">
        <div className="flex min-w-0 items-center gap-2">
          <span className="flex size-7 shrink-0 items-center justify-center rounded-md bg-accent text-primary">
            <Server className="size-3.5" />
          </span>
          <span className="break-all font-mono text-xs">{name}</span>
        </div>
        <Badge variant={rate >= 90 ? "success" : "secondary"}>
          {total ? `${rate}%` : "未使用"}
        </Badge>
      </div>
      <div className="h-1.5 overflow-hidden rounded-full bg-muted">
        <div
          className={cn(
            "h-full rounded-full transition-all",
            rate >= 90 ? "bg-primary" : "bg-foreground/60",
          )}
          style={{
            width: `${Math.min(100, Math.max(0, (stat.weight / 2) * 100))}%`,
          }}
        />
      </div>
      <div className="mt-2.5 flex justify-between text-[11px] text-muted-foreground">
        <span>
          成功 {stat.success_count} · 失败 {stat.error_count}
        </span>
        <span>权重 {stat.weight.toFixed(2)}</span>
      </div>
    </div>
  );
}
export function StatusStat({
  label,
  value,
  icon: Icon,
  detail,
  tone = "default",
}: {
  label: string;
  value: React.ReactNode;
  icon: React.ElementType;
  detail?: string;
  tone?: "default" | "good" | "bad";
}) {
  return (
    <div className="rounded-xl border bg-card p-4 shadow-xs">
      <div className="flex items-start justify-between">
        <span className="text-xs text-muted-foreground">{label}</span>
        <span
          className={cn(
            "flex size-7 items-center justify-center rounded-md",
            tone === "good"
              ? "bg-accent text-primary"
              : tone === "bad"
                ? "bg-destructive/10 text-destructive"
                : "bg-muted text-muted-foreground",
          )}
        >
          <Icon className="size-4" />
        </span>
      </div>
      <div
        className={cn(
          "mt-3 text-xl font-semibold tracking-tight",
          tone === "good" && "text-primary",
          tone === "bad" && "text-destructive",
        )}
      >
        {value}
      </div>
      <div className="mt-1 text-[11px] text-muted-foreground">{detail}</div>
    </div>
  );
}
