import { Dice5Icon } from "lucide-react";

import { Button } from "~/components/ui/button";
import { ToggleGroup } from "~/components/ui/toggle-group";
import { ToggleGroupItem } from "~/components/ui/toggle-group-item";
import { MascotArt } from "~/features/bots/mascot-art";
import {
  type Mascot,
  mascotColorNames,
  mascotTileColors,
  mascotEyes,
  mascotMouths,
  mascotPartLabel,
  mascotShapes,
  randomMascot,
} from "~/features/bots/mascot-parts";
import { cn } from "~/lib/utils";

function PartRow<K extends "shape" | "eyes" | "mouth">({
  label,
  part,
  choices,
  mascot,
  onChange,
}: {
  label: string;
  part: K;
  choices: readonly Mascot[K][];
  mascot: Mascot;
  onChange: (mascot: Mascot) => void;
}) {
  return (
    <div className="flex flex-col gap-1.5">
      <span className="text-xs text-muted-foreground">{label}</span>
      <ToggleGroup
        aria-label={label}
        className="flex-wrap gap-1"
        value={[mascot[part]]}
        onValueChange={(value: unknown[]) => {
          const next = choices.find((choice) => choice === value[0]);
          if (next !== undefined) onChange({ ...mascot, [part]: next });
        }}
      >
        {choices.map((choice) => (
          <ToggleGroupItem
            key={choice}
            value={choice}
            aria-label={mascotPartLabel(choice)}
            className="size-8 p-0.5"
          >
            <MascotArt mascot={{ ...mascot, [part]: choice }} className="size-7" />
          </ToggleGroupItem>
        ))}
      </ToggleGroup>
    </div>
  );
}

export function MascotPicker({
  mascot,
  onChange,
}: {
  mascot: Mascot;
  onChange: (mascot: Mascot) => void;
}) {
  return (
    <div className="flex w-[27rem] max-w-[calc(100vw-2rem)] flex-col gap-3">
      <Button
        type="button"
        size="sm"
        variant="outline"
        className="self-start"
        onClick={() => onChange(randomMascot())}
      >
        <Dice5Icon />
        Reroll
      </Button>
      <PartRow
        label="Shape"
        part="shape"
        choices={mascotShapes}
        mascot={mascot}
        onChange={onChange}
      />
      <PartRow label="Eyes" part="eyes" choices={mascotEyes} mascot={mascot} onChange={onChange} />
      <PartRow
        label="Mouth"
        part="mouth"
        choices={mascotMouths}
        mascot={mascot}
        onChange={onChange}
      />
      <div className="flex flex-col gap-1.5">
        <span className="text-xs text-muted-foreground">Color</span>
        <ToggleGroup
          aria-label="Color"
          className="flex-wrap gap-1"
          value={[mascot.color]}
          onValueChange={(value: unknown[]) => {
            const next = mascotColorNames.find((color) => color === value[0]);
            if (next !== undefined) onChange({ ...mascot, color: next });
          }}
        >
          {mascotColorNames.map((color) => (
            <ToggleGroupItem
              key={color}
              value={color}
              aria-label={mascotPartLabel(color)}
              className="size-7 rounded-full p-0 before:rounded-full"
            >
              <span
                aria-hidden
                className={cn(
                  "size-4 rounded-full ring-offset-2 ring-offset-popover",
                  color === mascot.color && "ring-2 ring-foreground",
                )}
                style={{ backgroundColor: mascotTileColors[color] }}
              />
            </ToggleGroupItem>
          ))}
        </ToggleGroup>
      </div>
    </div>
  );
}
