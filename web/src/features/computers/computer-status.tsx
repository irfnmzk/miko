import { TriangleAlertIcon } from "lucide-react";

import type { Computer } from "~/api/types";
import { Button } from "~/components/ui/button";
import { computerStatusText, needsImageUpdate } from "~/features/computers/computer-text";

export function ComputerStatus({
  computer,
  busy,
  onUpdate,
}: {
  computer: Computer;
  busy: boolean;
  onUpdate: () => void;
}) {
  if (!needsImageUpdate(computer)) {
    return (
      <span className="shrink-0 text-xs text-muted-foreground">{computerStatusText(computer)}</span>
    );
  }
  return (
    <span className="flex shrink-0 items-center gap-3">
      <span className="flex items-center gap-1.5 text-xs text-warning-foreground">
        <TriangleAlertIcon aria-hidden className="size-3.5" />
        {computerStatusText(computer)}
      </span>
      <Button size="xs" variant="outline" disabled={busy} onClick={onUpdate}>
        Update
      </Button>
    </span>
  );
}
