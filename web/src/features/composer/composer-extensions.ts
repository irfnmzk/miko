import { CodeBlock } from "@tiptap/extension-code-block";
import { TaskItem } from "@tiptap/extension-task-item";
import { TaskList } from "@tiptap/extension-task-list";
import { ReactNodeViewRenderer } from "@tiptap/react";
import StarterKit from "@tiptap/starter-kit";

import { ComposerBotMentionNode } from "~/features/composer/composer-bot-mention-node";
import { ComposerCodeBlockView } from "~/features/composer/composer-code-block-view";
import { ComposerMentionNode } from "~/features/composer/composer-mention-node";

const ComposerCodeBlock = CodeBlock.extend({
  addNodeView() {
    return ReactNodeViewRenderer(ComposerCodeBlockView, {
      stopEvent: ({ event }) =>
        event.target instanceof Element &&
        event.target.closest(".chat-markdown-codeblock-header") !== null,
    });
  },
}).configure({ exitOnTripleEnter: false, exitOnArrowDown: true });

export const composerExtensions = [
  StarterKit.configure({
    codeBlock: false,
    link: false,
    underline: false,
    dropcursor: false,
    gapcursor: false,
    trailingNode: false,
  }),
  ComposerCodeBlock,
  TaskList,
  TaskItem.configure({ nested: true }),
  ComposerMentionNode,
  ComposerBotMentionNode,
];
