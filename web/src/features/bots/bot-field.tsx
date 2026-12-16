import type { ReactNode } from "react";

export function BotField({ label, children }: { label: string; children: ReactNode }) {
  return (
    <div className="flex min-w-0 flex-col gap-1.5">
      <span className="text-label text-muted-foreground">{label}</span>
      {children}
    </div>
  );
}
