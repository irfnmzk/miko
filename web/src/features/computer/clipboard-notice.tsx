export function ClipboardNotice({ text }: { text: string }) {
  return (
    <p
      role="status"
      className="pointer-events-none absolute top-3 left-1/2 -translate-x-1/2 rounded-full bg-foreground/85 px-3 py-1 text-xs text-background shadow-sm"
    >
      {text}
    </p>
  );
}
