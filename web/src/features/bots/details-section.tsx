import type { ReactNode } from "react";

export function DetailsSection({
  title,
  meta,
  children,
}: {
  title: string;
  meta?: ReactNode;
  children: ReactNode;
}) {
  return (
    <section
      aria-label={title}
      className="flex flex-col gap-2 border-t border-border/60 px-4 py-4 light:border-transparent"
    >
      <div className="flex min-h-5 items-center gap-2">
        <h3 className="min-w-0 flex-1 text-subheading text-foreground">{title}</h3>
        {meta === undefined ? null : (
          <span className="shrink-0 text-xs text-secondary-label tabular-nums">{meta}</span>
        )}
      </div>
      {children}
    </section>
  );
}
