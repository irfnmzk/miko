import type { MentionTarget } from "~/features/composer/composer-command-items";
import type { MarkdownTree } from "~/features/markdown/markdown-tree";

export function withMentions(tree: MarkdownTree, _members: readonly MentionTarget[]): MarkdownTree {
  return tree;
}
