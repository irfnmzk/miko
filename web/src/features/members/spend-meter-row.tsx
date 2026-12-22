import { CreditsBar } from "~/features/harnesses/kiro/credits-bar";

export function SpendMeterRow({
  label,
  value,
  percent,
  left,
}: {
  label: string;
  value: string;
  percent: number;
  left: string;
}) {
  return (
    <li className="flex flex-col gap-2 px-4 py-3 text-sm">
      <span className="flex items-center justify-between gap-4">
        <span className="text-foreground">{label}</span>
        <span className="text-muted-foreground tabular-nums">{value}</span>
      </span>
      <span className="flex">
        <CreditsBar label={`${label} used this month`} percent={percent} />
      </span>
      <span className="text-xs text-muted-foreground">{left}</span>
    </li>
  );
}
