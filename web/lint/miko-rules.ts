import { defineRule, definePlugin } from "@oxlint/plugins";

const noComments = defineRule({
  meta: {
    type: "problem",
    docs: {
      description: "Reject every comment. Names, small functions and test names carry the meaning.",
    },
  },
  create(context) {
    for (const comment of context.sourceCode.getAllComments()) {
      context.report({
        loc: comment.loc,
        message:
          "Comments are not allowed in miko. Say it with a name, a smaller function or a test.",
      });
    }
    return {};
  },
});

export default definePlugin({
  meta: { name: "miko" },
  rules: {
    "no-comments": noComments,
  },
});
