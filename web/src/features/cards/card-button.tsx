import type { ReactNode } from "react";

import { cardButtonClassName } from "~/features/cards/card-button-classes";

export function CardButton({
  primary = false,
  selected = false,
  disabled,
  onClick,
  children,
}: {
  primary?: boolean;
  selected?: boolean;
  disabled: boolean;
  onClick: () => void;
  children: ReactNode;
}) {
  return (
    <button
      type="button"
      aria-pressed={selected || undefined}
      disabled={disabled}
      onClick={onClick}
      className={cardButtonClassName(primary || selected)}
    >
      <span className="min-w-0 wrap-anywhere">{children}</span>
    </button>
  );
}
