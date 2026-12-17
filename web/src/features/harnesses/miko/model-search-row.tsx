import { CheckIcon, PlusIcon } from "lucide-react";

import type { EndpointModel } from "~/api/types";
import { ModelLogo } from "~/components/icons/model-logo";
import { Button } from "~/components/ui/button";
import { modelDetailLine } from "~/features/harnesses/miko/model-filter";
import { VisionBadge } from "~/features/harnesses/miko/vision-badge";

export function ModelSearchRow({
  model,
  busy,
  onAdd,
}: {
  model: EndpointModel;
  busy: boolean;
  onAdd: () => void;
}) {
  return (
    <li className="flex min-w-0 items-center gap-3 px-4 py-2.5">
      <ModelLogo logo={model.logo} name={model.vendor || model.name} />
      <span className="flex min-w-0 flex-1 flex-col">
        <span className="truncate text-sm text-foreground">{model.name}</span>
        <span className="flex min-w-0 items-center gap-1.5">
          <span className="truncate text-xs text-muted-foreground">{modelDetailLine(model)}</span>
          {model.images ? <VisionBadge /> : null}
        </span>
      </span>
      {model.pinned ? (
        <span className="flex shrink-0 items-center gap-1 text-xs text-muted-foreground">
          <CheckIcon className="size-3.5" />
          Added
        </span>
      ) : (
        <Button size="sm" variant="outline" disabled={busy} onClick={onAdd}>
          <PlusIcon />
          Add
        </Button>
      )}
    </li>
  );
}
