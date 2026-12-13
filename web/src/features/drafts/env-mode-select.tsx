import { Select } from "@base-ui/react/select";
import { FolderGit2Icon, FolderIcon } from "lucide-react";

import { SelectGroupLabel } from "~/components/ui/select-group-label";
import { SelectItem } from "~/components/ui/select-item";
import { SelectPopup } from "~/components/ui/select-popup";
import { ComposerContextLabel } from "~/features/chat/composer-context-label";
import { composerControlClassName } from "~/features/chat/composer-control-classes";
import type { DraftMode } from "~/state/drafts-store";

const envModeLabels: Record<DraftMode, string> = {
  local: "Current checkout",
  worktree: "New worktree",
};

const envModeItems = [
  { value: "local", label: envModeLabels.local },
  { value: "worktree", label: envModeLabels.worktree },
];

function isDraftMode(value: unknown): value is DraftMode {
  return value === "local" || value === "worktree";
}

export function EnvModeSelect({
  mode,
  onModeChange,
}: {
  mode: DraftMode;
  onModeChange: (mode: DraftMode) => void;
}) {
  return (
    <Select.Root
      modal={false}
      value={mode}
      items={envModeItems}
      onValueChange={(value) => {
        if (isDraftMode(value)) onModeChange(value);
      }}
    >
      <Select.Trigger
        className={composerControlClassName("xs", "min-w-0 shrink")}
        aria-label="Workspace"
        title={envModeLabels[mode]}
        data-composer-context-control
      >
        {mode === "worktree" ? (
          <FolderGit2Icon className="size-3" />
        ) : (
          <FolderIcon className="size-3" />
        )}
        <ComposerContextLabel>
          <Select.Value />
        </ComposerContextLabel>
      </Select.Trigger>
      <SelectPopup alignItemWithTrigger={false}>
        <Select.Group>
          <SelectGroupLabel>Workspace</SelectGroupLabel>
          <SelectItem value="local">
            <span className="inline-flex items-center gap-1.5">
              <FolderIcon className="size-3" />
              {envModeLabels.local}
            </span>
          </SelectItem>
          <SelectItem value="worktree">
            <span className="inline-flex items-center gap-1.5">
              <FolderGit2Icon className="size-3" />
              {envModeLabels.worktree}
            </span>
          </SelectItem>
        </Select.Group>
      </SelectPopup>
    </Select.Root>
  );
}
