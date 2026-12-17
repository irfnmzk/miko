const dialogBackdropBaseClassName =
  "fixed inset-0 z-[55] transition-all duration-200 data-ending-style:opacity-0 data-starting-style:opacity-0";

const dialogPopupBaseClassName =
  "-translate-y-[calc(1.25rem*var(--nested-dialogs))] relative flex min-h-0 w-full min-w-0 scale-[calc(1-0.1*var(--nested-dialogs))] flex-col opacity-[calc(1-0.1*var(--nested-dialogs))] outline-none transition-[scale,opacity,translate] duration-200 ease-in-out will-change-transform data-nested:data-ending-style:translate-y-8 data-nested:data-starting-style:translate-y-8 data-nested-dialog-open:origin-top data-ending-style:scale-98 data-starting-style:scale-98 data-ending-style:opacity-0 data-starting-style:opacity-0 [-webkit-app-region:no-drag]";

export const dialogBackdropClassName = `dialog-backdrop ${dialogBackdropBaseClassName}`;

export const dialogPopupClassName = `dialog-glass ${dialogPopupBaseClassName} rounded-2xl border`;

export const dialogMobileSheetClassName =
  "max-sm:max-w-none max-sm:rounded-none max-sm:border-x-0 max-sm:border-t max-sm:border-b-0 max-sm:opacity-[calc(1-min(var(--nested-dialogs),1))] max-sm:data-ending-style:translate-y-4 max-sm:data-starting-style:translate-y-4";

export const dialogViewportClassName =
  "fixed inset-0 max-md:bottom-auto max-md:h-[var(--visual-viewport-height,100dvh)] z-[55] grid grid-rows-[1fr_auto_1fr] justify-items-center p-4 [-webkit-app-region:no-drag] max-sm:grid-rows-[1fr_auto] max-sm:p-0 max-sm:pt-12";

export const dialogFooterClassName =
  "flex flex-col-reverse gap-2 border-t bg-muted/72 px-6 py-4 sm:flex-row sm:flex-wrap sm:justify-end sm:rounded-b-[calc(var(--radius-2xl)-1px)]";

export const dialogTitleClassName = "wrap-anywhere text-title";
