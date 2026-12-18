import { MascotEyesArt, MascotMouthArt } from "~/features/bots/mascot-face";
import {
  type MascotMood,
  moodEyes,
  moodMouth,
  moodWobbleSeconds,
} from "~/features/bots/mascot-mood";
import { type Mascot, mascotTileColors } from "~/features/bots/mascot-parts";
import { MascotSprout } from "~/features/bots/mascot-sprout";
import { SlimeBody } from "~/features/bots/slime-body";
import { slimeFace } from "~/features/bots/slime-outline";
import { useReducedMotion } from "~/lib/use-reduced-motion";
import { cn } from "~/lib/utils";

export function MascotArt({
  mascot,
  mood = "idle",
  className,
}: {
  mascot: Mascot;
  mood?: MascotMood;
  className?: string;
}) {
  const reduced = useReducedMotion();
  const shown = reduced ? "still" : mood;
  const tile = mascotTileColors[mascot.color];
  const face = slimeFace(mascot.shape);
  return (
    <svg
      aria-hidden="true"
      data-slot="bot-picture"
      viewBox="0 0 100 100"
      className={cn("size-8 shrink-0 select-none", className)}
    >
      <rect width="100" height="100" rx="22" fill={tile} />
      <g className="mascot-body" data-mood={shown}>
        {mascot.shape === "sprout" ? <MascotSprout topY={face.topY} /> : null}
        <SlimeBody shape={mascot.shape} seconds={moodWobbleSeconds[shown]} />
        <g className={shown === "working" ? "mascot-glance" : undefined}>
          <MascotEyesArt
            eyes={moodEyes(mood, mascot.eyes)}
            y={face.eyesY}
            spread={face.spread}
            ink={tile}
          />
        </g>
        <MascotMouthArt mouth={moodMouth(mood, mascot.mouth)} y={face.mouthY} ink={tile} />
      </g>
    </svg>
  );
}
