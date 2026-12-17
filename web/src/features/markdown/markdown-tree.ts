import rehypeRaw from "rehype-raw";
import rehypeSanitize, { defaultSchema, type Options as SanitizeSchema } from "rehype-sanitize";
import remarkGfm from "remark-gfm";
import remarkMath from "remark-math";
import remarkParse from "remark-parse";
import remarkRehype from "remark-rehype";
import { unified } from "unified";

const sanitizeSchema: SanitizeSchema = {
  ...defaultSchema,
  attributes: {
    ...defaultSchema.attributes,
    "*": (defaultSchema.attributes?.["*"] ?? []).filter((attribute) => attribute !== "title"),
    code: [["className", /^language-./, "math-inline", "math-display"]],
  },
  protocols: {
    ...defaultSchema.protocols,
    href: [...(defaultSchema.protocols?.["href"] ?? []), "task"],
  },
};

const processor = unified()
  .use(remarkParse)
  .use(remarkGfm)
  .use(remarkMath, { singleDollarTextMath: false })
  .use(remarkRehype, { allowDangerousHtml: true })
  .use(rehypeRaw)
  .use(rehypeSanitize, sanitizeSchema)
  .freeze();

export type MarkdownTree = ReturnType<typeof processor.runSync>;

const maxCachedChars = 500_000;
const entryOverhead = 200;
const cache = new Map<string, MarkdownTree>();
let cachedChars = 0;

function remember(text: string, tree: MarkdownTree) {
  const size = text.length + entryOverhead;
  if (size > maxCachedChars / 4) return;
  cache.set(text, tree);
  cachedChars += size;
  for (const oldest of cache.keys()) {
    if (cachedChars <= maxCachedChars) break;
    cache.delete(oldest);
    cachedChars -= oldest.length + entryOverhead;
  }
}

function parse(text: string): MarkdownTree {
  try {
    return processor.runSync(processor.parse(text));
  } catch {
    return { type: "root", children: [{ type: "text", value: text }] };
  }
}

export function markdownTree(text: string): MarkdownTree {
  const cached = cache.get(text);
  if (cached !== undefined) {
    cache.delete(text);
    cache.set(text, cached);
    return cached;
  }
  const tree = parse(text);
  remember(text, tree);
  return tree;
}
