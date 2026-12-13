import { ComposerContextStrip } from "~/features/chat/composer-context-strip";
import type { DraftWorkspace } from "~/features/drafts/draft-workspace";
import { EnvModeSelect } from "~/features/drafts/env-mode-select";
import { GitSetupAction } from "~/features/drafts/git-setup-action";
import { useGitSetup } from "~/features/drafts/use-git-setup";
import { WorktreeBranchInput } from "~/features/drafts/worktree-branch-input";
import { type Draft, updateDraft } from "~/state/drafts-store";

export function DraftContextStrip({
  draft,
  workspace,
}: {
  draft: Draft;
  workspace: DraftWorkspace;
}) {
  const gitSetup = useGitSetup(draft.id, draft.projectId);
  const startsWorktree = workspace.effectiveMode === "worktree";

  return (
    <ComposerContextStrip>
      <div className="flex min-h-7 min-w-10 flex-1 items-center gap-1 sm:min-h-6">
        {workspace.worktreeAvailable ? (
          <EnvModeSelect
            mode={workspace.effectiveMode}
            onModeChange={(mode) => updateDraft(draft.id, { mode, error: null })}
          />
        ) : null}
        {workspace.gitSetup ? (
          <GitSetupAction
            setup={workspace.gitSetup}
            pending={gitSetup.pending}
            onRun={gitSetup.runGitSetup}
          />
        ) : null}
        {startsWorktree ? (
          <WorktreeBranchInput
            label="New branch name"
            value={draft.branch}
            placeholder="Branch name"
            onValueChange={(branch) => updateDraft(draft.id, { branch, error: null })}
          />
        ) : null}
      </div>
      {startsWorktree ? (
        <WorktreeBranchInput
          label="Base branch"
          prefix="From"
          value={workspace.baseBranch}
          placeholder="main"
          onValueChange={(baseBranch) => updateDraft(draft.id, { baseBranch, error: null })}
          className="flex-initial justify-end @xl/composer-surface:ml-auto"
        />
      ) : null}
    </ComposerContextStrip>
  );
}
