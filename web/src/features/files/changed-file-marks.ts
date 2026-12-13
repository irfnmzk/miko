import type { FileDiffMetadata } from "@pierre/diffs";
import type { GitStatus, GitStatusEntry } from "@pierre/trees";

import { fileDiffPath } from "~/features/diff/diff-rendering";

const statusByChangeType: Record<FileDiffMetadata["type"], GitStatus> = {
  change: "modified",
  "rename-pure": "renamed",
  "rename-changed": "renamed",
  new: "added",
  deleted: "deleted",
};

export function changedFileMarks(files: readonly FileDiffMetadata[]): GitStatusEntry[] {
  return files
    .map((file) => ({ path: fileDiffPath(file), status: statusByChangeType[file.type] }))
    .filter((mark) => mark.path !== "");
}
