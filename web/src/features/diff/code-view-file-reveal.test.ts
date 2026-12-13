import { describe, expect, it } from "vite-plus/test";

import type { CodeViewScrollTarget } from "@pierre/diffs";
import {
  createCodeViewFileReveal,
  type FileRevealViewer,
} from "~/features/diff/code-view-file-reveal";

function fakeViewer(items: Record<string, { collapsed?: boolean }>, renderedItems = ["item"]) {
  const scrolls: CodeViewScrollTarget[] = [];
  const viewer: FileRevealViewer = {
    getInstance: () => ({ getRenderedItems: () => renderedItems }),
    getItem: (id) => items[id],
    scrollTo: (target) => scrolls.push(target),
  };
  return { viewer, scrolls };
}

describe("createCodeViewFileReveal", () => {
  it("scrolls to a file the viewer holds", () => {
    const reveal = createCodeViewFileReveal();
    const { viewer, scrolls } = fakeViewer({ file: {} });
    reveal.attach(viewer);
    reveal.request("file");
    expect(scrolls).toEqual([{ type: "item", id: "file", align: "start" }]);
  });

  it("scrolls once more on the next render, which can lose the first scroll, then stops", () => {
    const reveal = createCodeViewFileReveal();
    const { viewer, scrolls } = fakeViewer({ file: {} });
    reveal.attach(viewer);
    reveal.request("file");
    reveal.flush();
    reveal.flush();
    expect(scrolls).toHaveLength(2);
  });

  it("waits until the viewer holds the file", () => {
    const reveal = createCodeViewFileReveal();
    const items: Record<string, { collapsed?: boolean }> = {};
    const { viewer, scrolls } = fakeViewer(items);
    reveal.attach(viewer);
    reveal.request("file");
    expect(scrolls).toHaveLength(0);
    items.file = {};
    reveal.flush();
    expect(scrolls).toHaveLength(1);
  });

  it("waits until the viewer has rendered its first items", () => {
    const reveal = createCodeViewFileReveal();
    const renderedItems: string[] = [];
    const { viewer, scrolls } = fakeViewer({ file: {} }, renderedItems);
    reveal.attach(viewer);
    reveal.request("file");
    expect(scrolls).toHaveLength(0);
    renderedItems.push("file");
    reveal.flush();
    expect(scrolls).toHaveLength(1);
  });

  it("waits while the file is collapsed", () => {
    const reveal = createCodeViewFileReveal();
    const { viewer, scrolls } = fakeViewer({ file: { collapsed: true } });
    reveal.attach(viewer);
    reveal.request("file");
    expect(scrolls).toHaveLength(0);
  });

  it("drops a reveal the user scrolled away from", () => {
    const reveal = createCodeViewFileReveal();
    const items: Record<string, { collapsed?: boolean }> = {};
    const { viewer, scrolls } = fakeViewer(items);
    reveal.attach(viewer);
    reveal.request("file");
    reveal.cancel();
    items.file = {};
    reveal.flush();
    expect(scrolls).toHaveLength(0);
  });
});
