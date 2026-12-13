import { Dialog as DialogPrimitive } from "@base-ui/react/dialog";

import { dialogBackdropClassName, dialogPopupClassName } from "~/components/ui/dialog-styles";
import { cn } from "~/lib/utils";

function CommandDialogPopup({ className, ...props }: DialogPrimitive.Popup.Props) {
  return (
    <DialogPrimitive.Portal>
      <DialogPrimitive.Backdrop
        className={cn(dialogBackdropClassName, "data-ending-style:pointer-events-none")}
        data-slot="command-dialog-backdrop"
      />
      <DialogPrimitive.Viewport
        className="pointer-events-none fixed inset-0 z-50 flex flex-col items-center px-4 pt-[max(--spacing(4),4vh)] pb-[max(--spacing(4),4vh)] [-webkit-app-region:no-drag] sm:pt-[max(min(25vh,calc(90vh-26.25rem)),10vh)] sm:pb-[10vh]"
        data-slot="command-dialog-viewport"
      >
        <DialogPrimitive.Popup
          className={cn(
            dialogPopupClassName,
            "pointer-events-auto max-h-105 max-w-xl text-foreground data-ending-style:pointer-events-none",
            className,
          )}
          data-slot="command-dialog-popup"
          {...props}
        />
      </DialogPrimitive.Viewport>
    </DialogPrimitive.Portal>
  );
}

export { CommandDialogPopup };
