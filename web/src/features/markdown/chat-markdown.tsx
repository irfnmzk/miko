import { toJsxRuntime } from "hast-util-to-jsx-runtime";
import { useMemo } from "react";
import { Fragment, jsx, jsxs } from "react/jsx-runtime";

import { markdownComponents } from "~/features/markdown/markdown-components";
import { markdownTree } from "~/features/markdown/markdown-tree";

export function ChatMarkdown({ text }: { text: string }) {
  return useMemo(
    () =>
      toJsxRuntime(markdownTree(text), {
        Fragment,
        jsx,
        jsxs,
        components: markdownComponents,
        ignoreInvalidStyle: true,
        passKeys: true,
        passNode: true,
      }),
    [text],
  );
}
