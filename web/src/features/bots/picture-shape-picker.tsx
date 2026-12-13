import { ToggleGroup } from "~/components/ui/toggle-group";
import { ToggleGroupItem } from "~/components/ui/toggle-group-item";
import { BotPicture } from "~/features/bots/bot-picture";
import {
  botPictureShapeLabel,
  botPictureShapes,
  type BotPictureShape,
} from "~/features/bots/bot-picture-options";
import type { ProjectIconColor } from "~/lib/project-identity";

function isShape(value: unknown): value is BotPictureShape {
  return botPictureShapes.some((shape) => shape === value);
}

export function PictureShapePicker({
  name,
  shape,
  color,
  onChange,
}: {
  name: string;
  shape: BotPictureShape;
  color: ProjectIconColor;
  onChange: (shape: BotPictureShape) => void;
}) {
  return (
    <ToggleGroup
      aria-label="Picture shape"
      variant="segmented"
      value={[shape]}
      onValueChange={(value: unknown[]) => {
        const next = value[0];
        if (isShape(next)) onChange(next);
      }}
    >
      {botPictureShapes.map((option) => (
        <ToggleGroupItem
          key={option}
          value={option}
          aria-label={botPictureShapeLabel(option)}
          className="h-8 px-2"
        >
          <BotPicture name={name} shape={option} color={color} className="size-6" />
        </ToggleGroupItem>
      ))}
    </ToggleGroup>
  );
}
