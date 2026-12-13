import type * as React from "react";

import { dialogFooterClassName } from "~/components/ui/dialog-styles";
import { cn } from "~/lib/utils";

function DialogFooter({ className, ...props }: React.ComponentProps<"div">) {
  return (
    <div className={cn(dialogFooterClassName, className)} data-slot="dialog-footer" {...props} />
  );
}

export { DialogFooter };
