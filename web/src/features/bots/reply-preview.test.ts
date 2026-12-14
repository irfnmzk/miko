import { describe, expect, it } from "vite-plus/test";

import { replyPreview } from "~/features/bots/reply-preview";

describe("replyPreview", () => {
  it("joins the lines of a reply into one", () => {
    expect(replyPreview("Done.\n\nThe disk is at 81%.")).toBe("Done. The disk is at 81%.");
  });

  it("drops markdown marks but keeps the words", () => {
    const reply = "## Status\n- **Disk** is `fine`\n1. See [the report](https://example.com)";
    expect(replyPreview(reply)).toBe("Status Disk is fine See the report");
  });

  it("keeps the code but not the fences", () => {
    expect(replyPreview("Run this:\n```bash\ndf -h\n```")).toBe("Run this: df -h");
  });

  it("names a page by its title", () => {
    const reply = 'Here it is:\n::miko-page{file="sales.html" title="Sales chart"}';
    expect(replyPreview(reply)).toBe("Here it is: Sales chart");
  });

  it("says a page was shared when it has no title", () => {
    expect(replyPreview('::miko-page{file="sales.html"}')).toBe("Shared a page");
  });

  it("is empty for an empty reply", () => {
    expect(replyPreview("  \n ")).toBe("");
  });
});
