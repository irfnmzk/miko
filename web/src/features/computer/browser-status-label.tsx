export function BrowserStatusLabel({ label }: { label: string }) {
  if (label === "") return null;
  return (
    <p className="pointer-events-none absolute inset-0 flex items-center justify-center px-4 text-center text-xs text-muted-foreground">
      {label}
    </p>
  );
}
