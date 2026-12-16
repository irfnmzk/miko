export function ValueRow({ label, value }: { label: string; value: string }) {
  return (
    <li className="flex items-center justify-between gap-4 px-4 py-3 text-sm">
      <span className="text-foreground">{label}</span>
      <span className="text-muted-foreground tabular-nums">{value}</span>
    </li>
  );
}
