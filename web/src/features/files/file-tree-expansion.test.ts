import { describe, expect, it } from "vite-plus/test";

import {
  areAllDirectoriesExpanded,
  coalesceReentrantCalls,
  onlyChildren,
  readExpandedDirectories,
  setAllDirectoriesExpanded,
  writeExpandedDirectories,
} from "~/features/files/file-tree-expansion";

function fakeDirectory(expanded: boolean) {
  const handle = {
    expanded,
    isDirectory: () => true,
    isExpanded: () => handle.expanded,
    expand: () => {
      handle.expanded = true;
    },
    collapse: () => {
      handle.expanded = false;
    },
  };
  return handle;
}

function fakeModel(items: Record<string, unknown>) {
  return { getItem: (path: string) => items[path] };
}

class MemoryStorage implements Storage {
  private values = new Map<string, string>();
  get length() {
    return this.values.size;
  }
  clear() {
    this.values.clear();
  }
  getItem(key: string) {
    return this.values.get(key) ?? null;
  }
  key(index: number) {
    return [...this.values.keys()][index] ?? null;
  }
  removeItem(key: string) {
    this.values.delete(key);
  }
  setItem(key: string, value: string) {
    this.values.set(key, value);
  }
}

describe("file tree expansion", () => {
  it("reports all folders expanded only when every one is open", () => {
    const model = fakeModel({ "src/": fakeDirectory(true), "docs/": fakeDirectory(false) });
    expect(areAllDirectoriesExpanded(model, ["src/", "docs/"])).toBe(false);
    expect(areAllDirectoriesExpanded(model, ["src/"])).toBe(true);
    expect(areAllDirectoriesExpanded(model, [])).toBe(false);
  });

  it("expands and collapses every listed folder", () => {
    const src = fakeDirectory(false);
    const docs = fakeDirectory(true);
    const model = fakeModel({ "src/": src, "docs/": docs, "readme.md": {} });
    setAllDirectoriesExpanded(model, ["src/", "docs/", "readme.md"], true);
    expect(src.expanded && docs.expanded).toBe(true);
    setAllDirectoriesExpanded(model, ["src/", "docs/"], false);
    expect(src.expanded || docs.expanded).toBe(false);
  });

  it("maps a folder to its only child, or null when it has several", () => {
    const children = onlyChildren([
      { path: "src", kind: "directory" },
      { path: "src/lib", kind: "directory" },
      { path: "src/lib/a.ts", kind: "file" },
      { path: "src/lib/b.ts", kind: "file" },
    ]);
    expect(children.get("src")).toEqual({ path: "src/lib", kind: "directory" });
    expect(children.get("src/lib")).toBeNull();
  });

  it("reruns a reentrant call once instead of nesting it", () => {
    let runs = 0;
    const run = coalesceReentrantCalls(() => {
      runs += 1;
      if (runs === 1) run();
    });
    run();
    expect(runs).toBe(2);
  });

  it("remembers open folders per root", () => {
    const storage = new MemoryStorage();
    writeExpandedDirectories(storage, "s1", ["src/", "src/lib/"]);
    writeExpandedDirectories(storage, "s2", ["docs/"]);
    expect(readExpandedDirectories(storage, "s1")).toEqual(["src/", "src/lib/"]);
    expect(readExpandedDirectories(storage, "s2")).toEqual(["docs/"]);
    writeExpandedDirectories(storage, "s1", []);
    expect(readExpandedDirectories(storage, "s1")).toEqual([]);
  });

  it("ignores stored data it cannot read", () => {
    const storage = new MemoryStorage();
    storage.setItem("miko.fileTreeExpandedDirectories", "not json");
    expect(readExpandedDirectories(storage, "s1")).toEqual([]);
  });
});
