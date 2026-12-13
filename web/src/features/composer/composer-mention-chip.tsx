import { NodeViewWrapper, type NodeViewProps } from "@tiptap/react";
import { use } from "react";

import { fileLinkDisplayName } from "~/features/composer/composer-file-link";
import { ComposerEditorContext } from "~/features/composer/composer-editor-context";
import { FileEntryIcon } from "~/features/files/file-entry-icon";
import { useAppearance } from "~/lib/use-appearance";
import { openFileInPanel } from "~/state/right-panel-store";

const chipSelectionClassName =
  "relative inline-flex min-w-0 max-w-full select-none items-baseline data-[composer-chip-selected]:after:pointer-events-none data-[composer-chip-selected]:after:absolute data-[composer-chip-selected]:after:inset-0 data-[composer-chip-selected]:after:rounded-sm data-[composer-chip-selected]:after:bg-[Highlight] data-[composer-chip-selected]:after:opacity-30 data-[composer-chip-selected]:after:content-['']";

const contextChipClassName =
  "inline-flex max-w-full items-center gap-[0.2em] font-medium leading-[normal] text-(--context-chip-ink) [--context-chip-ink:var(--context-chip-message-ink,var(--context-chip-accent))] [--context-chip-accent:var(--context-chip-mention)] [--document-icon-stroke:var(--context-chip-ink)] [&_svg]:block [&_svg]:size-[1em] [&_svg]:shrink-0 [&_svg]:self-center [button&]:cursor-pointer focus-visible:outline-2 focus-visible:-outline-offset-2 focus-visible:outline-current rounded-sm";

const contextChipLabelClassName =
  "block min-w-0 self-baseline overflow-x-clip text-ellipsis whitespace-nowrap underline decoration-transparent decoration-1 underline-offset-[0.2em] transition-colors motion-reduce:transition-none [:is(button:enabled,a):hover>&]:decoration-current";

export function ComposerMentionChip({ node, selected }: NodeViewProps) {
  const appearance = useAppearance();
  const { sessionId } = use(ComposerEditorContext);
  const path = typeof node.attrs.path === "string" ? node.attrs.path : "";

  return (
    <NodeViewWrapper
      as="span"
      className={chipSelectionClassName}
      data-composer-chip-selected={selected || undefined}
    >
      <button
        type="button"
        dir="ltr"
        className={contextChipClassName}
        data-slot="context-chip"
        data-composer-mention-chip="true"
        contentEditable={false}
        spellCheck={false}
        title={path}
        aria-label={`Preview ${path}`}
        onClick={() => {
          if (sessionId !== null) openFileInPanel(sessionId, path);
        }}
      >
        <FileEntryIcon path={path} appearance={appearance} />
        <span className={contextChipLabelClassName} data-slot="context-chip-label">
          {fileLinkDisplayName(path)}
        </span>
      </button>
    </NodeViewWrapper>
  );
}
