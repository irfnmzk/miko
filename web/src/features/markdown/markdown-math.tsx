import katex from "katex";
import "katex/dist/katex.min.css";

export default function MarkdownMath({ tex, display }: { tex: string; display: boolean }) {
  const html = katex.renderToString(tex, { displayMode: display, throwOnError: false });
  const Tag = display ? "div" : "span";
  return (
    <Tag
      data-markdown-math=""
      className={display ? "my-[0.65rem] max-w-full overflow-x-auto" : undefined}
      dangerouslySetInnerHTML={{ __html: html }}
    />
  );
}
