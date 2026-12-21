import type { ReactNode } from "react";

export type StatTileProps = {
  label: string;
  value: string;
  caption?: string;
  action?: ReactNode;
};

export function StatTile({ label, value, caption, action }: StatTileProps) {
  return (
    <div className="rounded-xl border bg-card text-card-foreground shadow-sm p-4">
      <div className="flex items-center justify-between">
        <span className="text-xs font-medium text-muted-foreground">{label}</span>
        {action}
      </div>
      <p className="mt-1 text-2xl font-bold tabular-nums">{value}</p>
      {caption ? <p className="text-xs text-muted-foreground">{caption}</p> : null}
    </div>
  );
}
