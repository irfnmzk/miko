import { CopyCodeButton } from "~/features/markdown/copy-code-button";
import { useHighlightedCode } from "~/features/markdown/use-highlighted-code";

export function MarkdownCodeBlock({ code, language }: { code: string; language: string }) {
  const highlighted = useHighlightedCode(code, language);

  return (
    <div
      dir="ltr"
      className="chat-markdown-codeblock my-[0.65rem] overflow-hidden rounded-lg border border-border/70 bg-secondary text-start leading-snug dark:border-transparent dark:bg-input/32"
      data-language={language || "text"}
      data-wrap="true"
    >
      <div className="chat-markdown-codeblock-header flex items-center justify-between gap-2 pt-1.5 pr-1.5 pb-0 pl-3 select-none">
        <span className="min-w-0 truncate font-mono text-2xs">{language || "text"}</span>
        <CopyCodeButton code={code} />
      </div>
      {highlighted === null ? (
        <div className="chat-markdown-shiki">
          <pre className="max-w-full overflow-x-auto px-3 pt-1 pb-2">
            <code className="font-mono">{code}</code>
          </pre>
        </div>
      ) : (
        <div
          className="chat-markdown-shiki [&_pre]:max-w-full [&_pre]:overflow-x-auto [&_pre]:px-3 [&_pre]:pt-1 [&_pre]:pb-2"
          dangerouslySetInnerHTML={{ __html: highlighted }}
        />
      )}
    </div>
  );
}
