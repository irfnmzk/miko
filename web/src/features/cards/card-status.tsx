import { CheckIcon, CornerDownRightIcon, XIcon } from "lucide-react";

export type CardStatusKind = "positive" | "negative" | "answered";

const statusIcons = {
  positive: CheckIcon,
  negative: XIcon,
  answered: CornerDownRightIcon,
};

export function CardStatus({ kind, text }: { kind: CardStatusKind; text: string }) {
  const Icon = statusIcons[kind];
  return (
    <p className="-mt-1 flex min-w-0 items-start gap-1 text-xs text-muted-foreground select-text">
      <Icon aria-hidden className="mt-px size-3.5 shrink-0" />
      <span className="min-w-0 wrap-anywhere">{text}</span>
    </p>
  );
}
