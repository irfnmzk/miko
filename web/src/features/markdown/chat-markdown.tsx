import { toJsxRuntime } from "hast-util-to-jsx-runtime";
import { useMemo } from "react";
import { Fragment, jsx, jsxs } from "react/jsx-runtime";

import type { MentionTarget } from "~/features/composer/composer-command-items";
import { markdownComponents } from "~/features/markdown/markdown-components";
import { withMentions } from "~/features/markdown/markdown-mentions";
import { markdownTree } from "~/features/markdown/markdown-tree";

const noMentions: readonly MentionTarget[] = [];

export function ChatMarkdown({
  text,
  mentions = noMentions,
}: {
  text: string;
  mentions?: readonly MentionTarget[];
}) {
  return useMemo(
    () =>
      toJsxRuntime(withMentions(markdownTree(text), mentions), {
        Fragment,
        jsx,
        jsxs,
        components: markdownComponents,
        ignoreInvalidStyle: true,
        passKeys: true,
        passNode: true,
      }),
    [text, mentions],
  );
}
