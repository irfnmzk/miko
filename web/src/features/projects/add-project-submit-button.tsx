import { Button } from "~/components/ui/button";
import { Kbd } from "~/components/ui/kbd";

export function AddProjectSubmitButton({
  disabled,
  submitting,
  shortcutLabel,
  onSubmit,
}: {
  disabled: boolean;
  submitting: boolean;
  shortcutLabel: string;
  onSubmit: () => void;
}) {
  return (
    <Button
      variant="outline"
      size="xs"
      className="absolute inset-e-2.5 top-1/2 -translate-y-1/2"
      aria-label="Add project"
      title={`Add (${shortcutLabel})`}
      disabled={disabled}
      onMouseDown={(event) => event.preventDefault()}
      onClick={onSubmit}
    >
      <span>{submitting ? "Adding" : "Add"}</span>
      <kbd
        className="pointer-events-none -me-0.5 inline-flex items-center gap-1"
        data-slot="kbd-group"
      >
        <Kbd>{shortcutLabel}</Kbd>
      </kbd>
    </Button>
  );
}
