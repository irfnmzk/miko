import { Dialog as DialogPrimitive } from "@base-ui/react/dialog";
import { XIcon } from "lucide-react";

import { Button } from "~/components/ui/button";
import {
  dialogBackdropClassName,
  dialogMobileSheetClassName,
  dialogPopupClassName,
  dialogViewportClassName,
} from "~/components/ui/dialog-styles";
import { cn } from "~/lib/utils";

function DialogPopup({ className, children, ...props }: DialogPrimitive.Popup.Props) {
  return (
    <DialogPrimitive.Portal>
      <DialogPrimitive.Backdrop
        forceRender
        className={dialogBackdropClassName}
        data-slot="dialog-backdrop"
      />
      <DialogPrimitive.Viewport className={dialogViewportClassName} data-slot="dialog-viewport">
        <DialogPrimitive.Popup
          className={cn(
            dialogPopupClassName,
            "row-start-2 max-h-full max-w-lg text-popover-foreground",
            dialogMobileSheetClassName,
            className,
          )}
          data-slot="dialog-popup"
          {...props}
        >
          {children}
          <DialogPrimitive.Close
            aria-label="Close"
            className="absolute end-2 top-2"
            render={<Button size="icon" variant="ghost" />}
          >
            <XIcon />
          </DialogPrimitive.Close>
        </DialogPrimitive.Popup>
      </DialogPrimitive.Viewport>
    </DialogPrimitive.Portal>
  );
}

export { DialogPopup };
