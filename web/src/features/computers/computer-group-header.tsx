export function ComputerGroupHeader({
  label,
  description,
}: {
  label: string;
  description: string;
}) {
  return (
    <li className="flex flex-col gap-0.5 bg-muted/40 px-4 pt-3 pb-2.5">
      <span className="text-label text-foreground">{label}</span>
      <span className="text-xs text-muted-foreground">{description}</span>
    </li>
  );
}
