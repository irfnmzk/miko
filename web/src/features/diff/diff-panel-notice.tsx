export function DiffPanelNotice({ children }: { children: string }) {
  return (
    <p className="shrink-0 border-b border-border/70 bg-muted/40 px-3 py-1.5 text-2xs text-muted-foreground">
      {children}
    </p>
  );
}
