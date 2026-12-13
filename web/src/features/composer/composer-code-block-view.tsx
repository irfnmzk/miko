import { NodeViewContent, NodeViewWrapper, type NodeViewProps } from "@tiptap/react";

import { CodeBlockLanguagePicker } from "~/features/composer/code-block-language-picker";
import { useAppearance } from "~/lib/use-appearance";

export function ComposerCodeBlockView({ node, editor, getPos, updateAttributes }: NodeViewProps) {
  const appearance = useAppearance();
  const language = typeof node.attrs.language === "string" ? node.attrs.language : "";

  const changeLanguage = (next: string) => {
    updateAttributes({ language: next || null });
    const position = getPos();
    if (typeof position === "number") {
      editor
        .chain()
        .focus(position + 1 + node.content.size)
        .run();
    }
  };

  return (
    <NodeViewWrapper
      dir="ltr"
      className="chat-markdown-codeblock my-[0.65rem] overflow-hidden rounded-lg border border-border/70 bg-secondary text-start leading-snug dark:border-transparent dark:bg-input/32"
      data-language={language || "text"}
      data-wrap="true"
    >
      <div
        contentEditable={false}
        className="chat-markdown-codeblock-header flex items-center justify-between gap-2 pt-1.5 pr-1.5 pb-0 pl-3 select-none"
      >
        <CodeBlockLanguagePicker
          language={language}
          appearance={appearance}
          disabled={!editor.isEditable}
          onChange={changeLanguage}
        />
      </div>
      <div className="chat-markdown-shiki">
        <pre className="max-w-full overflow-x-auto px-3 pt-1 pb-2">
          <NodeViewContent<"code">
            as="code"
            className="block min-h-[1lh] font-mono whitespace-pre-wrap text-inherit [overflow-wrap:anywhere]"
          />
        </pre>
      </div>
    </NodeViewWrapper>
  );
}
