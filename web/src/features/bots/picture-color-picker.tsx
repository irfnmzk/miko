import { ToggleGroup } from "~/components/ui/toggle-group";
import { ToggleGroupItem } from "~/components/ui/toggle-group-item";
import { type BotPictureColor, botPictureColors } from "~/features/bots/bot-picture-options";
import { projectIconColorClassName } from "~/lib/project-identity";
import { cn } from "~/lib/utils";

function isColor(value: unknown): value is BotPictureColor {
  return botPictureColors.some((color) => color === value);
}

export function PictureColorPicker({
  color,
  onChange,
}: {
  color: string;
  onChange: (color: BotPictureColor) => void;
}) {
  return (
    <ToggleGroup
      aria-label="Picture color"
      variant="default"
      className="flex-wrap"
      value={[color]}
      onValueChange={(value: unknown[]) => {
        const next = value[0];
        if (isColor(next)) onChange(next);
      }}
    >
      {botPictureColors.map((option) => (
        <ToggleGroupItem
          key={option}
          value={option}
          aria-label={option}
          size="sm"
          className="rounded-full before:rounded-full"
        >
          <span
            aria-hidden
            className={cn(
              "size-4 rounded-full bg-current ring-offset-2 ring-offset-popover",
              projectIconColorClassName(option),
              option === color && "ring-2 ring-current",
            )}
          />
        </ToggleGroupItem>
      ))}
    </ToggleGroup>
  );
}
