import { cn } from "~/lib/utils";

export const columnRowClassName =
  "flex h-8 w-full shrink-0 cursor-pointer items-center gap-2 rounded-sm px-2 text-left text-sm text-foreground outline-none hover:bg-foreground/[0.09] focus-visible:bg-foreground/[0.09] disabled:cursor-not-allowed disabled:opacity-64";

export const optionRowClassName = cn(columnRowClassName, "h-auto py-1");
