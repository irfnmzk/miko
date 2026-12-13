import { ChevronDownIcon, ChevronRightIcon } from "lucide-react";
import { memo } from "react";

import { Button } from "~/components/ui/button";
import { LabeledTooltipTrigger } from "~/components/ui/labeled-tooltip-trigger";

export const DiffFileCollapseToggle = memo(function DiffFileCollapseToggle({
  filePath,
  fileKey,
  collapsed,
  onToggle,
}: {
  filePath: string;
  fileKey: string;
  collapsed: boolean;
  onToggle: (fileKey: string) => void;
}) {
  return (
    <LabeledTooltipTrigger
      render={
        <Button
          size="icon-micro"
          variant="ghost"
          className="-ms-0.5"
          aria-label={collapsed ? `Expand ${filePath}` : `Collapse ${filePath}`}
          aria-expanded={!collapsed}
          data-diff-file-key={fileKey}
          onClick={(event) => {
            event.stopPropagation();
            onToggle(fileKey);
          }}
        />
      }
      label={collapsed ? "Expand diff" : "Collapse diff"}
    >
      {collapsed ? (
        <ChevronRightIcon className="size-4 text-muted-foreground/80" />
      ) : (
        <ChevronDownIcon className="size-4 text-muted-foreground/80" />
      )}
    </LabeledTooltipTrigger>
  );
});
