import { cn } from "~/lib/utils";

export function ChoiceRow({
  label,
  selected,
  disabled,
  onSelect,
}: {
  label: string;
  selected: boolean;
  disabled: boolean;
  onSelect: () => void;
}) {
  return (
    <button
      type="button"
      aria-pressed={selected}
      disabled={disabled}
      onClick={onSelect}
      className={cn(
        "flex min-h-10 w-full cursor-pointer items-center rounded-xl px-3.5 py-2 text-left text-sm outline-none transition-colors focus-visible:ring-2 focus-visible:ring-ring disabled:pointer-events-none disabled:opacity-50",
        selected ? "bg-foreground text-background" : "bg-muted/60 text-foreground hover:bg-muted",
      )}
    >
      <span className="min-w-0 wrap-anywhere">{label}</span>
    </button>
  );
}
