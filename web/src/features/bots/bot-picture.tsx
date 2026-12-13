import {
  botInitials,
  botPictureShape,
  type BotPictureShape,
} from "~/features/bots/bot-picture-options";
import { type ProjectIconColor, projectIconColorClassName } from "~/lib/project-identity";
import { cn } from "~/lib/utils";

const tileFill = "color-mix(in srgb, currentColor 16%, transparent)";

function PictureTile({ shape }: { shape: BotPictureShape }) {
  if (shape === "circle") return <circle cx="8" cy="8" r="8" fill={tileFill} />;
  if (shape === "hexagon") {
    return <polygon points="8,0 15,4 15,12 8,16 1,12 1,4" fill={tileFill} strokeLinejoin="round" />;
  }
  return <rect width="16" height="16" rx="4" fill={tileFill} />;
}

export function BotPicture({
  name,
  shape,
  color,
  className,
}: {
  name: string;
  shape: string;
  color: ProjectIconColor;
  className?: string;
}) {
  const initials = botInitials(name);
  const twoLetters = Array.from(initials).length > 1;
  return (
    <span
      aria-hidden="true"
      data-slot="bot-picture"
      className={cn("inline-flex size-8 shrink-0 items-center justify-center", className)}
    >
      <svg
        viewBox="0 0 16 16"
        className={cn("size-full select-none", projectIconColorClassName(color))}
      >
        <PictureTile shape={botPictureShape(shape)} />
        <text
          x="8"
          y="8"
          dominantBaseline="central"
          textAnchor="middle"
          fill="currentColor"
          fontSize={twoLetters ? "6.5" : "7.5"}
          fontWeight="650"
          textRendering="geometricPrecision"
        >
          {initials}
        </text>
      </svg>
    </span>
  );
}
