import { cn } from "~/lib/utils";

const decimal = new Intl.NumberFormat(undefined, { maximumFractionDigits: 1 });

function compactCount(value: number, unit: number, suffix: string): string {
  const scaled = value / unit;
  const shown =
    scaled < 10 ? decimal.format(Math.round(value / (unit / 10)) / 10) : Math.round(scaled);
  return `${shown}${suffix}`;
}

export function formatCompactDiffCount(value: number): string {
  if (value < 1000) return String(value);
  if (value < 999_500) return compactCount(value, 1000, "k");
  if (value < 999_500_000) return compactCount(value, 1_000_000, "m");
  return compactCount(value, 1_000_000_000, "b");
}

export function DiffStatLabel({
  additions,
  deletions,
  className,
}: {
  additions: number;
  deletions: number;
  className?: string;
}) {
  return (
    <span
      role="group"
      aria-label={`${additions} additions, ${deletions} deletions`}
      className={cn("inline-flex items-center gap-1 tabular-nums align-middle", className)}
    >
      <span aria-hidden="true" className="font-mono text-diff-addition-foreground">
        +{formatCompactDiffCount(additions)}
      </span>
      <span aria-hidden="true" className="font-mono text-diff-deletion-foreground">
        -{formatCompactDiffCount(deletions)}
      </span>
    </span>
  );
}
