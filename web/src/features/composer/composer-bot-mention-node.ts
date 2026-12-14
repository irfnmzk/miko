import { Node } from "@tiptap/core";
import { ReactNodeViewRenderer } from "@tiptap/react";

import { ComposerBotMentionChip } from "~/features/composer/composer-bot-mention-chip";

export const ComposerBotMentionNode = Node.create({
  name: "composerBotMention",
  group: "inline",
  inline: true,
  atom: true,
  selectable: true,
  addAttributes() {
    return { botId: { default: "" }, name: { default: "" } };
  },
  parseHTML() {
    return [{ tag: "span[data-composer-bot-mention]" }];
  },
  renderHTML({ HTMLAttributes }) {
    return ["span", { "data-composer-bot-mention": "", ...HTMLAttributes }];
  },
  renderText({ node }) {
    return `@${String(node.attrs.name)}`;
  },
  addNodeView() {
    return ReactNodeViewRenderer(ComposerBotMentionChip);
  },
});
