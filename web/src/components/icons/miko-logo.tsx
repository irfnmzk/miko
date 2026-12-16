import { cn } from "~/lib/utils";

export function MikoLogo({ className }: { className?: string }) {
  return <img alt="" aria-hidden src="/icon.svg" className={cn("shrink-0", className)} />;
}
