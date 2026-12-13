import type { Editor } from "@tiptap/core";
import { EditorContent } from "@tiptap/react";

import { ComposerEditorContext } from "~/features/composer/composer-editor-context";

export function ComposerPromptEditor({
  editor,
  sessionId,
  isEmpty,
  placeholder,
}: {
  editor: Editor;
  sessionId: string | null;
  isEmpty: boolean;
  placeholder: string;
}) {
  return (
    <ComposerEditorContext value={{ sessionId }}>
      <div className="relative grid grid-cols-[minmax(0,1fr)] font-(family-name:--font-composer,var(--font-sans)) text-(length:--font-size-prompt,var(--text-sm)) max-sm:pointer-coarse:text-(length:--font-size-prompt-touch)">
        <EditorContent editor={editor} className="col-start-1 row-start-1" />
        {isEmpty ? (
          <div
            dir="auto"
            className="pointer-events-none relative col-start-1 row-start-1 text-start leading-relaxed wrap-break-word text-placeholder"
          >
            {placeholder}
          </div>
        ) : null}
      </div>
    </ComposerEditorContext>
  );
}
