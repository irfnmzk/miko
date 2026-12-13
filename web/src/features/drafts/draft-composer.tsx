import { ComposerForm } from "~/features/chat/composer-form";
import { DraftContextStrip } from "~/features/drafts/draft-context-strip";
import type { DraftWorkspace } from "~/features/drafts/draft-workspace";
import { useDraftComposer } from "~/features/drafts/use-draft-composer";
import type { Draft } from "~/state/drafts-store";

export function DraftComposer({ draft, workspace }: { draft: Draft; workspace: DraftWorkspace }) {
  const composer = useDraftComposer(draft, workspace);

  return (
    <ComposerForm
      text={draft.text}
      onTextChange={composer.changeText}
      onKeyDown={composer.handleKeyDown}
      onSubmit={composer.handleSubmit}
      canSend={composer.canSend}
      sending={composer.sending}
      contextStrip={
        workspace.project ? <DraftContextStrip draft={draft} workspace={workspace} /> : undefined
      }
    />
  );
}
