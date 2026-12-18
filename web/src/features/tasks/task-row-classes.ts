const taskRowHoverClassName =
  "rounded-lg hover:bg-foreground/8 has-data-popup-open:bg-foreground/8";

export const taskRowItemClassName = `flex min-w-0 items-center gap-1 pr-1 ${taskRowHoverClassName}`;

export const taskCardClassName = `relative flex min-w-0 flex-col ${taskRowHoverClassName}`;

export const taskCardLineClassName = "flex min-w-0 items-center gap-1 pr-1";

export const taskRowClassName =
  "flex min-w-0 flex-1 cursor-pointer items-center gap-2 rounded-lg py-2 pl-2 text-left outline-none focus-visible:ring-2 focus-visible:ring-ring";

export const taskCardOpenClassName = `${taskRowClassName} after:absolute after:inset-0 after:rounded-lg after:content-['']`;
