import { NodeViewWrapper, type NodeViewProps } from "@tiptap/react";

import { MentionLabel } from "~/features/bots/mention-label";

export function ComposerBotMentionChip({ node, selected }: NodeViewProps) {
  const botId = typeof node.attrs.botId === "string" ? node.attrs.botId : "";
  const name = typeof node.attrs.name === "string" ? node.attrs.name : "";
  return (
    <NodeViewWrapper
      as="span"
      contentEditable={false}
      className="select-none"
      data-composer-chip-selected={selected || undefined}
    >
      <MentionLabel botId={botId} name={name} />
    </NodeViewWrapper>
  );
}
