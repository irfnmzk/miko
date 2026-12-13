import { Dialog as DialogPrimitive } from "@base-ui/react/dialog";

import { dialogTitleClassName } from "~/components/ui/dialog-styles";
import { cn } from "~/lib/utils";

function DialogTitle({ className, ...props }: DialogPrimitive.Title.Props) {
  return (
    <DialogPrimitive.Title
      className={cn(dialogTitleClassName, className)}
      data-slot="dialog-title"
      {...props}
    />
  );
}

export { DialogTitle };
