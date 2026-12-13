import { createContext } from "react";

export interface ComposerEditorScope {
  sessionId: string | null;
}

export const ComposerEditorContext = createContext<ComposerEditorScope>({ sessionId: null });
