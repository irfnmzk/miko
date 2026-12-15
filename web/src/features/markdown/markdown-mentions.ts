import type { MentionTarget } from "~/features/composer/composer-command-items";
import { mentionParts } from "~/features/groups/mention-parts";
import type { MarkdownTree } from "~/features/markdown/markdown-tree";

type RootChild = MarkdownTree["children"][number];
type HastElement = Extract<RootChild, { type: "element" }>;
type ElementChild = HastElement["children"][number];
type HastText = Extract<ElementChild, { type: "text" }>;

const untouchedTags = new Set(["a", "code", "pre"]);

function mentionElement(botId: string, name: string): HastElement {
  return {
    type: "element",
    tagName: "span",
    properties: { dataMentionBotId: botId, dataMentionName: name },
    children: [{ type: "text", value: `@${name}` }],
  };
}

function splitText(node: HastText, members: readonly MentionTarget[]): ElementChild[] {
  const parts = mentionParts(node.value, members);
  if (parts.length === 1 && parts[0]?.kind === "text") return [node];
  return parts.map((part) =>
    part.kind === "text"
      ? { type: "text", value: part.text }
      : mentionElement(part.botId, part.name),
  );
}

function mentionChildren(
  children: readonly ElementChild[],
  members: readonly MentionTarget[],
): ElementChild[] {
  return children.flatMap((child) => {
    if (child.type === "text") return splitText(child, members);
    if (child.type !== "element" || untouchedTags.has(child.tagName)) return [child];
    return [{ ...child, children: mentionChildren(child.children, members) }];
  });
}

export function withMentions(tree: MarkdownTree, members: readonly MentionTarget[]): MarkdownTree {
  if (members.length === 0) return tree;
  const children = tree.children.flatMap((child): RootChild[] => {
    if (child.type === "text") return splitText(child, members);
    if (child.type !== "element" || untouchedTags.has(child.tagName)) return [child];
    return [{ ...child, children: mentionChildren(child.children, members) }];
  });
  return { ...tree, children };
}
