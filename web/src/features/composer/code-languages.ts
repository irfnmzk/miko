export interface CodeBlockLanguage {
  readonly id: string;
  readonly label: string;
}

export const codeBlockLanguages: readonly CodeBlockLanguage[] = [
  { id: "", label: "Plain text" },
  { id: "asm", label: "Assembly" },
  { id: "bash", label: "Bash" },
  { id: "c", label: "C" },
  { id: "cpp", label: "C++" },
  { id: "csharp", label: "C#" },
  { id: "css", label: "CSS" },
  { id: "dart", label: "Dart" },
  { id: "diff", label: "Diff" },
  { id: "dockerfile", label: "Dockerfile" },
  { id: "elixir", label: "Elixir" },
  { id: "go", label: "Go" },
  { id: "graphql", label: "GraphQL" },
  { id: "haskell", label: "Haskell" },
  { id: "html", label: "HTML" },
  { id: "java", label: "Java" },
  { id: "javascript", label: "JavaScript" },
  { id: "json", label: "JSON" },
  { id: "jsx", label: "JSX" },
  { id: "kotlin", label: "Kotlin" },
  { id: "lua", label: "Lua" },
  { id: "markdown", label: "Markdown" },
  { id: "php", label: "PHP" },
  { id: "powershell", label: "PowerShell" },
  { id: "python", label: "Python" },
  { id: "r", label: "R" },
  { id: "ruby", label: "Ruby" },
  { id: "rust", label: "Rust" },
  { id: "scala", label: "Scala" },
  { id: "scss", label: "SCSS" },
  { id: "sql", label: "SQL" },
  { id: "svelte", label: "Svelte" },
  { id: "swift", label: "Swift" },
  { id: "systemverilog", label: "SystemVerilog" },
  { id: "toml", label: "TOML" },
  { id: "tsx", label: "TSX" },
  { id: "typescript", label: "TypeScript" },
  { id: "verilog", label: "Verilog" },
  { id: "vhdl", label: "VHDL" },
  { id: "vue", label: "Vue" },
  { id: "xml", label: "XML" },
  { id: "yaml", label: "YAML" },
  { id: "zig", label: "Zig" },
];

const languageAliases: Record<string, string> = {
  assembly: "asm",
  cs: "csharp",
  "c++": "cpp",
  js: "javascript",
  md: "markdown",
  plaintext: "",
  py: "python",
  rb: "ruby",
  rs: "rust",
  s: "asm",
  sh: "bash",
  shell: "bash",
  sv: "systemverilog",
  "system-verilog": "systemverilog",
  text: "",
  ts: "typescript",
  txt: "",
  yml: "yaml",
};

const fileNameByLanguage: Record<string, string> = {
  asm: "file.asm",
  bash: "file.sh",
  c: "file.c",
  cpp: "file.cpp",
  csharp: "file.cs",
  css: "file.css",
  dart: "file.dart",
  diff: "file.diff",
  dockerfile: "Dockerfile",
  elixir: "file.ex",
  go: "file.go",
  graphql: "file.graphql",
  haskell: "file.hs",
  html: "file.html",
  java: "file.java",
  javascript: "file.js",
  json: "file.json",
  jsx: "file.jsx",
  kotlin: "file.kt",
  lua: "file.lua",
  markdown: "file.md",
  php: "file.php",
  powershell: "file.ps1",
  python: "file.py",
  r: "file.r",
  ruby: "file.rb",
  rust: "file.rs",
  scala: "file.scala",
  scss: "file.scss",
  sql: "file.sql",
  svelte: "file.svelte",
  swift: "file.swift",
  systemverilog: "file.sv",
  toml: "file.toml",
  tsx: "file.tsx",
  typescript: "file.ts",
  verilog: "file.v",
  vhdl: "file.vhd",
  vue: "file.vue",
  xml: "file.xml",
  yaml: "file.yaml",
  zig: "file.zig",
};

export function codeLanguageEntry(language: string): CodeBlockLanguage | null {
  const key = language.toLowerCase();
  const id = (Object.hasOwn(languageAliases, key) ? languageAliases[key] : undefined) ?? key;
  return codeBlockLanguages.find((entry) => entry.id === id) ?? null;
}

export function filterCodeLanguages(
  items: readonly CodeBlockLanguage[],
  query: string,
): readonly CodeBlockLanguage[] {
  const needle = query.trim().toLowerCase();
  if (!needle) return items;
  const aliasId = codeLanguageEntry(needle)?.id;
  const aliased = items.find((entry) => entry.id === aliasId);
  const matches = items.filter(
    (entry) =>
      entry !== aliased &&
      (entry.label.toLowerCase().includes(needle) || entry.id.includes(needle)),
  );
  return aliased ? [aliased, ...matches] : matches;
}

export function codeLanguageLabel(language: string): string {
  return codeLanguageEntry(language)?.label ?? language;
}

export function languageFileName(language: string): string {
  const id = codeLanguageEntry(language)?.id ?? language;
  return fileNameByLanguage[id] ?? "file.txt";
}
