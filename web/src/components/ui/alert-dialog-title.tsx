import { AlertDialog as AlertDialogPrimitive } from "@base-ui/react/alert-dialog";

import { dialogTitleClassName } from "~/components/ui/dialog-styles";
import { cn } from "~/lib/utils";

function AlertDialogTitle({ className, ...props }: AlertDialogPrimitive.Title.Props) {
  return (
    <AlertDialogPrimitive.Title
      className={cn(dialogTitleClassName, "shrink-0", className)}
      data-slot="alert-dialog-title"
      {...props}
    />
  );
}

export { AlertDialogTitle };
