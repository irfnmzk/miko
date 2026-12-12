import { cn } from "~/lib/utils";

export const composerOutlineClassName =
  "after:pointer-events-none after:absolute after:inset-0 after:rounded-[inherit] after:border after:border-(--chat-composer-contrast-outline) dark:after:inset-shadow-2xs dark:after:inset-shadow-(color:--chat-composer-highlight)";

export function composerMainSurfaceClassName(className?: string) {
  return cn(
    "group relative z-10 rounded-2xl p-px",
    composerOutlineClassName,
    "after:z-20 after:hidden",
    className,
  );
}
