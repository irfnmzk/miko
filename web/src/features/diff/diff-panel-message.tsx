export function DiffPanelMessage({ children }: { children: string }) {
  return (
    <div className="flex flex-1 items-center justify-center px-5 text-center text-xs text-muted-foreground/70">
      <p>{children}</p>
    </div>
  );
}
