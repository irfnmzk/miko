import { formatCredits } from "~/features/harnesses/kiro/usage-text";
import { formatDollars } from "~/features/harnesses/miko/model-filter";

const dollarUnit = "usd";
const tokenUnit = "tokens";

const tokenFormat = new Intl.NumberFormat(undefined, {
  notation: "compact",
  maximumFractionDigits: 1,
});

export function formatSpend(unit: string, amount: number): string {
  if (unit === dollarUnit) return formatDollars(amount);
  if (unit === tokenUnit) return tokenFormat.format(amount);
  return formatCredits(amount);
}

export function unitWord(unit: string): string {
  if (unit === dollarUnit) return "dollars";
  if (unit === tokenUnit) return "tokens";
  return "credits";
}

export function amountText(unit: string, amount: number): string {
  const shown = formatSpend(unit, amount);
  return unit === dollarUnit ? shown : `${shown} ${unitWord(unit)}`;
}
