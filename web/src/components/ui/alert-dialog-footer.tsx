import type * as React from "react";

import { dialogFooterClassName } from "~/components/ui/dialog-styles";
import { cn } from "~/lib/utils";

function AlertDialogFooter({ className, ...props }: React.ComponentProps<"div">) {
  return (
    <div
      className={cn(dialogFooterClassName, className)}
      data-slot="alert-dialog-footer"
      {...props}
    />
  );
}

export { AlertDialogFooter };
