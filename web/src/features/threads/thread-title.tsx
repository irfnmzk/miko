export function ThreadTitle({ title }: { title: string }) {
  return (
    <h2 className="min-w-0 truncate text-heading text-foreground" dir="auto">
      {title}
    </h2>
  );
}
