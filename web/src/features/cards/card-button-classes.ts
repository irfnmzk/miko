import { cn } from "~/lib/utils";

export function cardButtonClassName(highlighted: boolean): string {
  return cn(
    "inline-flex min-h-8 max-w-full cursor-pointer items-center justify-center rounded-full px-3.5 py-1 text-sm font-medium outline-none transition-[background-color,scale] active:scale-[0.97] focus-visible:ring-2 focus-visible:ring-ring disabled:pointer-events-none disabled:opacity-50",
    highlighted
      ? "bg-foreground text-background hover:bg-foreground/90"
      : "border border-border bg-background text-foreground hover:bg-accent",
  );
}
