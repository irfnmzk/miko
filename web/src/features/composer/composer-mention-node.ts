import { Node } from "@tiptap/core";
import { ReactNodeViewRenderer } from "@tiptap/react";

import { ComposerMentionChip } from "~/features/composer/composer-mention-chip";

export const ComposerMentionNode = Node.create({
  name: "composerMention",
  group: "inline",
  inline: true,
  atom: true,
  selectable: true,
  addAttributes() {
    return { path: { default: "" } };
  },
  parseHTML() {
    return [{ tag: "span[data-composer-mention]" }];
  },
  renderHTML({ HTMLAttributes }) {
    return ["span", { "data-composer-mention": "", ...HTMLAttributes }];
  },
  renderText({ node }) {
    return `@${String(node.attrs.path)}`;
  },
  addNodeView() {
    return ReactNodeViewRenderer(ComposerMentionChip);
  },
});
