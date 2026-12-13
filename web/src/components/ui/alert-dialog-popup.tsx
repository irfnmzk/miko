import { AlertDialog as AlertDialogPrimitive } from "@base-ui/react/alert-dialog";

import {
  dialogBackdropClassName,
  dialogMobileSheetClassName,
  dialogPopupClassName,
  dialogViewportClassName,
} from "~/components/ui/dialog-styles";
import { cn } from "~/lib/utils";

function AlertDialogPopup({ className, ...props }: AlertDialogPrimitive.Popup.Props) {
  return (
    <AlertDialogPrimitive.Portal>
      <AlertDialogPrimitive.Backdrop
        forceRender
        className={dialogBackdropClassName}
        data-slot="alert-dialog-backdrop"
      />
      <AlertDialogPrimitive.Viewport
        className={dialogViewportClassName}
        data-slot="alert-dialog-viewport"
      >
        <AlertDialogPrimitive.Popup
          className={cn(
            dialogPopupClassName,
            "row-start-2 max-h-full max-w-lg text-popover-foreground",
            dialogMobileSheetClassName,
            className,
          )}
          data-slot="alert-dialog-popup"
          {...props}
        />
      </AlertDialogPrimitive.Viewport>
    </AlertDialogPrimitive.Portal>
  );
}

export { AlertDialogPopup };
