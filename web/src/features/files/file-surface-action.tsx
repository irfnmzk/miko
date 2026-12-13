import type { ReactNode } from "react";

import { Button } from "~/components/ui/button";
import { LabeledTooltipTrigger } from "~/components/ui/labeled-tooltip-trigger";
import { Toggle } from "~/components/ui/toggle";

export function FileSurfaceAction({
  label,
  pressed,
  onPress,
  children,
}: {
  label: string;
  pressed?: boolean;
  onPress: () => void;
  children: ReactNode;
}) {
  const control =
    pressed === undefined ? (
      <Button
        type="button"
        className="shrink-0"
        onClick={onPress}
        aria-label={label}
        variant="ghost"
        size="icon-sm"
      >
        {children}
      </Button>
    ) : (
      <Toggle
        className="shrink-0"
        pressed={pressed}
        onPressedChange={onPress}
        aria-label={label}
        variant="ghost"
        size="sm"
      >
        {children}
      </Toggle>
    );
  return <LabeledTooltipTrigger render={control} label={label} />;
}
