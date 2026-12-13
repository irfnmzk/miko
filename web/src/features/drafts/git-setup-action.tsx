import { GitBranchPlusIcon } from "lucide-react";

import { composerControlClassName } from "~/features/chat/composer-control-classes";
import type { GitSetup } from "~/features/drafts/draft-workspace";

const labels = {
  initialize: { idle: "Initialize Git", pending: "Initializing..." },
  "first-commit": { idle: "Create first commit", pending: "Committing..." },
} as const;

export function GitSetupAction({
  setup,
  pending,
  onRun,
}: {
  setup: Exclude<GitSetup, null>;
  pending: boolean;
  onRun: () => void;
}) {
  return (
    <button
      type="button"
      className={composerControlClassName("xs", "min-w-0 shrink")}
      disabled={pending}
      onClick={onRun}
      data-composer-context-control
    >
      <GitBranchPlusIcon className="size-3.5" aria-hidden />
      <span className="ml-0.5">{pending ? labels[setup].pending : labels[setup].idle}</span>
    </button>
  );
}
