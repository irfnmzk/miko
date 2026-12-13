import type { Editor } from "@tiptap/core";
import { useRef } from "react";

import { caretOnEdge, plainTextContent } from "~/features/composer/composer-editor-state";
import { serializeComposerDoc } from "~/features/composer/composer-markdown";
import {
  type PromptHistoryEntry,
  type PromptHistoryPosition,
  stepPromptHistory,
} from "~/features/composer/composer-prompt-history";

export function usePromptHistory(entries: readonly PromptHistoryEntry[]) {
  const positionRef = useRef<PromptHistoryPosition | null>(null);

  return {
    reset: () => {
      positionRef.current = null;
    },
    navigate: (
      editor: Editor,
      direction: "backward" | "forward",
      event: KeyboardEvent,
    ): boolean => {
      if (event.altKey || event.metaKey || event.ctrlKey) return false;
      if (!caretOnEdge(editor.view, direction === "backward" ? "start" : "end")) return false;
      const step = stepPromptHistory({
        direction,
        entries,
        position: positionRef.current,
        currentPrompt: serializeComposerDoc(editor.getJSON()),
      });
      if (step === null) return false;
      positionRef.current = step.position;
      editor
        .chain()
        .setContent(plainTextContent(step.prompt), { emitUpdate: true })
        .focus("end")
        .run();
      return true;
    },
  };
}
