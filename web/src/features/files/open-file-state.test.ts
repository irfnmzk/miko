import { describe, expect, it } from "vite-plus/test";

import type { FileContent } from "~/api/types";
import {
  conflictedFile,
  editedFile,
  hasUnsavedChanges,
  overwritingFile,
  receivedFile,
  reloadedFile,
  savedFile,
} from "~/features/files/open-file-state";

function fileContent(content: string, revision: string): FileContent {
  return { path: "src/app.ts", content, revision, size: content.length, editable: true };
}

describe("open file state", () => {
  it("keeps an unsaved draft and its base revision when the file is read again", () => {
    const edited = editedFile(receivedFile(undefined, fileContent("a", "r1")), "ab");
    const reread = receivedFile(edited, fileContent("agent", "r2"));
    expect(reread.draft).toBe("ab");
    expect(reread.revision).toBe("r1");
    expect(hasUnsavedChanges(reread)).toBe(true);
  });

  it("takes the file on disk when there is no draft", () => {
    const reread = receivedFile(
      receivedFile(undefined, fileContent("a", "r1")),
      fileContent("b", "r2"),
    );
    expect(reread.content).toBe("b");
    expect(reread.revision).toBe("r2");
  });

  it("clears the draft and takes the new revision after saving it", () => {
    const edited = editedFile(receivedFile(undefined, fileContent("a", "r1")), "ab");
    const saved = savedFile(edited, "ab", fileContent("ab", "r2"));
    expect(saved.draft).toBeNull();
    expect(saved.revision).toBe("r2");
    expect(saved.content).toBe("ab");
  });

  it("keeps a newer draft typed while an older one was saving", () => {
    const edited = editedFile(receivedFile(undefined, fileContent("a", "r1")), "abc");
    const saved = savedFile(edited, "ab", fileContent("ab", "r2"));
    expect(saved.draft).toBe("abc");
    expect(saved.revision).toBe("r2");
  });

  it("reloading a conflict drops the draft and shows the file on disk", () => {
    const edited = editedFile(receivedFile(undefined, fileContent("a", "r1")), "ab");
    const conflicted = conflictedFile(edited, fileContent("agent", "r9"));
    const reloaded = reloadedFile(conflicted);
    expect(reloaded.draft).toBeNull();
    expect(reloaded.conflict).toBeNull();
    expect(reloaded.content).toBe("agent");
    expect(reloaded.revision).toBe("r9");
  });

  it("overwriting a conflict keeps the draft and saves over the disk revision", () => {
    const edited = editedFile(receivedFile(undefined, fileContent("a", "r1")), "ab");
    const conflicted = conflictedFile(edited, fileContent("agent", "r9"));
    const overwriting = overwritingFile(conflicted);
    expect(overwriting.draft).toBe("ab");
    expect(overwriting.conflict).toBeNull();
    expect(overwriting.revision).toBe("r9");
  });
});
