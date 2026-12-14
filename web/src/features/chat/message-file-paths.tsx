export function MessageFilePaths({ paths }: { paths: string[] }) {
  return (
    <ul className="flex flex-wrap gap-1.5" aria-label="Files">
      {paths.map((path) => (
        <li
          key={path}
          className="max-w-full truncate rounded-md border border-border bg-muted/40 px-2 py-0.5 font-mono text-2xs text-muted-foreground"
          title={path}
        >
          {path}
        </li>
      ))}
    </ul>
  );
}
