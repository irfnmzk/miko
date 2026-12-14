import type { ReactNode } from "react";

export function CardShell({
  label,
  kind,
  children,
}: {
  label: string;
  kind: string;
  children: ReactNode;
}) {
  return (
    <div
      role="group"
      aria-label={label}
      className="my-1 flex w-full max-w-md min-w-0 flex-col gap-3 rounded-2xl border border-border/50 bg-card p-4"
      data-card-kind={kind}
    >
      {children}
    </div>
  );
}
