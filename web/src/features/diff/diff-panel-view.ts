import type { SessionDiff } from "~/api/types";
import type { RenderablePatch } from "~/features/diff/diff-rendering";

export type DiffPanelView =
  | { kind: "loading" }
  | { kind: "error"; message: string }
  | { kind: "not-repository" }
  | { kind: "no-changes" }
  | { kind: "no-patch" }
  | { kind: "raw"; text: string; reason: string }
  | { kind: "files" };

export function diffPanelView(
  diff: SessionDiff | null,
  error: string | null,
  renderable: RenderablePatch | null,
): DiffPanelView {
  if (diff === null)
    return error === null ? { kind: "loading" } : { kind: "error", message: error };
  if (!diff.isRepository) return { kind: "not-repository" };
  if (renderable === null) return diff.truncated ? { kind: "no-patch" } : { kind: "no-changes" };
  if (renderable.kind === "raw") {
    return { kind: "raw", text: renderable.text, reason: renderable.reason };
  }
  return { kind: "files" };
}
