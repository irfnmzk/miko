import { describe, expect, it } from "vite-plus/test";

import { markdownTree, type MarkdownTree } from "~/features/markdown/markdown-tree";

interface Node {
  type: string;
  tagName?: string;
  value?: string;
  properties?: Record<string, unknown>;
  children?: Node[];
}

function elements(tree: MarkdownTree): Node[] {
  const found: Node[] = [];
  const visit = (node: Node) => {
    if (node.type === "element") found.push(node);
    node.children?.forEach(visit);
  };
  visit(tree);
  return found;
}

const tags = (text: string) => elements(markdownTree(text)).map((node) => node.tagName);

describe("markdownTree", () => {
  it("renders bold, lists, tables and fenced code", () => {
    expect(tags("**bold**")).toEqual(["p", "strong"]);
    expect(tags("- one\n- two")).toEqual(["ul", "li", "li"]);
    expect(tags("| a | b |\n|---|---|\n| 1 | 2 |")).toContain("table");
    const code = elements(markdownTree("```go\nfmt.Println()\n```")).find(
      (node) => node.tagName === "code",
    );
    expect(code?.properties?.className).toEqual(["language-go"]);
  });

  it("removes scripts, event handlers and javascript links", () => {
    const nodes = elements(
      markdownTree(
        '<script>alert(1)</script><img src="x" onerror="alert(1)">[x](javascript:alert(1))',
      ),
    );
    expect(nodes.some((node) => node.tagName === "script")).toBe(false);
    expect(nodes.find((node) => node.tagName === "img")?.properties?.onError).toBeUndefined();
    expect(nodes.find((node) => node.tagName === "a")?.properties?.href).toBeUndefined();
  });

  it("marks math for the math renderer and leaves prices alone", () => {
    const inline = elements(markdownTree("Area is $$\\pi r^2$$ today")).find(
      (node) => node.tagName === "code",
    );
    expect(inline?.properties?.className).toEqual(["language-math", "math-inline"]);
    expect(tags("It costs $5 and $10.")).toEqual(["p"]);
  });

  it("parses partial markdown while text streams", () => {
    for (const partial of [
      "**bo",
      "```ts\nconst a",
      "| a | b |\n|--",
      "[link](http",
      "$$\\frac{1",
    ]) {
      expect(() => markdownTree(partial)).not.toThrow();
    }
  });
});

describe("task links", () => {
  it("keeps a task: link and its text", () => {
    const tree = markdownTree("See [Competitor pricing](task:a2bb98d0) now.");
    expect(JSON.stringify(tree)).toContain('"href":"task:a2bb98d0"');
    expect(JSON.stringify(tree)).toContain("Competitor pricing");
  });
});
