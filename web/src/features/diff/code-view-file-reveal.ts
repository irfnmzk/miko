import type { CodeViewScrollTarget } from "@pierre/diffs";

interface RenderedCodeView {
  getRenderedItems(): readonly unknown[];
}

export interface FileRevealViewer {
  getInstance(): RenderedCodeView | undefined;
  getItem(id: string): { collapsed?: boolean } | undefined;
  scrollTo(target: CodeViewScrollTarget): void;
}

export interface CodeViewFileReveal {
  attach: (viewer: FileRevealViewer | null) => void;
  request: (fileKey: string) => void;
  cancel: () => void;
  flush: () => void;
}

interface PendingReveal {
  fileKey: string;
  settling: boolean;
}

function canScrollTo(viewer: FileRevealViewer, fileKey: string): boolean {
  const instance = viewer.getInstance();
  if (instance === undefined || instance.getRenderedItems().length === 0) return false;
  const item = viewer.getItem(fileKey);
  return item !== undefined && item.collapsed !== true;
}

export function createCodeViewFileReveal(): CodeViewFileReveal {
  let viewer: FileRevealViewer | null = null;
  let pending: PendingReveal | null = null;

  const flush = () => {
    if (pending === null || viewer === null) return;
    if (!canScrollTo(viewer, pending.fileKey)) return;
    const { fileKey, settling } = pending;
    pending = settling ? null : { fileKey, settling: true };
    viewer.scrollTo({ type: "item", id: fileKey, align: "start" });
  };

  return {
    attach(next) {
      viewer = next;
      flush();
    },
    request(fileKey) {
      pending = { fileKey, settling: false };
      flush();
    },
    cancel() {
      pending = null;
    },
    flush,
  };
}
