export function ChatHeading({ label }: { label: string }) {
  return (
    <p className="flex h-8 items-center px-2 pt-3 text-xs font-medium text-sidebar-muted-foreground max-md:text-sm">
      {label}
    </p>
  );
}
