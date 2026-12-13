import type { Toggle as TogglePrimitive } from "@base-ui/react/toggle";
import { use } from "react";

import { Toggle } from "~/components/ui/toggle";
import { ToggleGroupContext, type ToggleGroupStyle } from "~/components/ui/toggle-group-context";

function ToggleGroupItem({
  className,
  children,
  variant,
  size,
  ...props
}: TogglePrimitive.Props & ToggleGroupStyle) {
  const context = use(ToggleGroupContext);
  const resolvedVariant = variant ?? context.variant;
  const resolvedSize = size ?? context.size;
  return (
    <Toggle
      className={className}
      data-size={resolvedSize}
      data-variant={resolvedVariant}
      size={resolvedSize}
      variant={resolvedVariant}
      {...props}
    >
      {children}
    </Toggle>
  );
}

export { ToggleGroupItem };
