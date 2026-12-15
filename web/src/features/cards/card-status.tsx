import { CheckIcon, CornerDownRightIcon, XIcon } from "lucide-react";

import { cn } from "~/lib/utils";

export type CardStatusKind = "positive" | "negative" | "answered";

const statusIcons = {
  positive: CheckIcon,
  negative: XIcon,
  answered: CornerDownRightIcon,
};

export function CardStatus({
  kind,
  text,
  inline = false,
}: {
  kind: CardStatusKind;
  text: string;
  inline?: boolean;
}) {
  const Icon = statusIcons[kind];
  return (
    <p
      className={cn(
        "flex min-w-0 items-start gap-1 text-xs text-muted-foreground select-text",
        !inline && "-mt-1",
      )}
    >
      <Icon aria-hidden className="mt-px size-3.5 shrink-0" />
      <span className="min-w-0 wrap-anywhere">{text}</span>
    </p>
  );
}
