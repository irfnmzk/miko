import { describe, expect, it } from "vite-plus/test";

import { flattenListings, withListing } from "~/features/files/directory-listings";
import type { TreeEntry } from "~/features/files/tree-entry";

const directory = (path: string): TreeEntry => ({ path, kind: "directory" });
const file = (path: string): TreeEntry => ({ path, kind: "file" });

describe("directory listings", () => {
  it("flattens listings in tree order, children after their folder", () => {
    const listings = new Map([
      ["", [directory("src"), file("readme.md")]],
      ["src", [file("src/app.ts")]],
    ]);
    expect(flattenListings(listings).map((entry) => entry.path)).toEqual([
      "src",
      "src/app.ts",
      "readme.md",
    ]);
  });

  it("drops listings of folders that are gone from their parent", () => {
    const listings = new Map([
      ["", [directory("src"), directory("old")]],
      ["old", [directory("old/deep")]],
      ["old/deep", [file("old/deep/a.ts")]],
      ["src", [file("src/app.ts")]],
    ]);
    const result = withListing(listings, "", [directory("src")]);
    expect(result.removed).toEqual(["old", "old/deep"]);
    expect([...result.listings.keys()]).toEqual(["", "src"]);
  });

  it("keeps the same listings when a folder reads back unchanged", () => {
    const listings = new Map([["", [file("readme.md")]]]);
    expect(withListing(listings, "", [file("readme.md")]).listings).toBe(listings);
  });
});
