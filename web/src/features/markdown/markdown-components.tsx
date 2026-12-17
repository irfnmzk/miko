import type { Components, ExtraProps } from "hast-util-to-jsx-runtime";
import { lazy, Suspense } from "react";

import { MentionLabel } from "~/features/bots/mention-label";
import { classNames, hastText } from "~/features/markdown/hast-text";
import { MarkdownCodeBlock } from "~/features/markdown/markdown-code-block";
import { TaskChip } from "~/features/tasks/task-chip";
import { taskIdOfHref } from "~/features/tasks/task-link";

const MarkdownMath = lazy(() => import("~/features/markdown/markdown-math"));

type HastElement = NonNullable<ExtraProps["node"]>;

function codeChild(node: HastElement | undefined): HastElement | undefined {
  for (const child of node?.children ?? []) {
    if (child.type === "element" && child.tagName === "code") return child;
  }
  return undefined;
}

function MathFormula({ tex, display }: { tex: string; display: boolean }) {
  return (
    <Suspense fallback={<code>{tex}</code>}>
      <MarkdownMath tex={tex} display={display} />
    </Suspense>
  );
}

function mentionOf(props: Record<string, unknown>): { botId: string; name: string } | null {
  const botId = props["data-mention-bot-id"];
  const name = props["data-mention-name"];
  if (typeof botId !== "string" || typeof name !== "string") return null;
  return { botId, name };
}

export const markdownComponents: Partial<Components> = {
  span: ({ node: _node, ...props }) => {
    const mention = mentionOf(props);
    if (mention) return <MentionLabel botId={mention.botId} name={mention.name} />;
    return <span {...props} />;
  },
  a: ({ node: _node, href, children, ...props }) => {
    const taskId = taskIdOfHref(href);
    if (taskId !== null) return <TaskChip taskId={taskId}>{children}</TaskChip>;
    const local = typeof href === "string" && href.startsWith("#");
    return (
      <a
        {...props}
        href={href}
        target={local ? undefined : "_blank"}
        rel={local ? undefined : "noopener noreferrer"}
      >
        {children}
      </a>
    );
  },
  pre: ({ node }) => {
    const code = codeChild(node);
    const classes = classNames(code?.properties.className);
    const text = hastText(code);
    if (classes.includes("math-display")) return <MathFormula tex={text} display />;
    const language = classes.find((name) => name.startsWith("language-"))?.slice(9) ?? "";
    return <MarkdownCodeBlock code={text.replace(/\n$/, "")} language={language} />;
  },
  code: ({ node, children, ...props }) => {
    if (classNames(node?.properties.className).includes("math-inline")) {
      return <MathFormula tex={hastText(node)} display={false} />;
    }
    return <code {...props}>{children}</code>;
  },
  table: ({ node: _node, ...props }) => (
    <div className="chat-markdown-table-container max-w-full overflow-x-auto">
      <table {...props} />
    </div>
  ),
};
