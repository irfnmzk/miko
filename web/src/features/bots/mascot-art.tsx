import type { ReactNode } from "react";

import {
  type Mascot,
  type MascotEyes,
  type MascotMouth,
  type MascotShape,
  mascotTileColors,
} from "~/features/bots/mascot-parts";
import { cn } from "~/lib/utils";

const bodyColor = "#ffffff";
const round = { strokeLinecap: "round", strokeLinejoin: "round" } as const;

const flowerPetals = Array.from({ length: 8 }, (_, index) => {
  const angle = (index * Math.PI) / 4;
  return { x: 50 + 18 * Math.cos(angle), y: 52 + 18 * Math.sin(angle) };
});

function Body({ shape, fill }: { shape: MascotShape; fill: string }) {
  switch (shape) {
    case "circle":
      return <circle cx="50" cy="52" r="30" fill={fill} />;
    case "squircle":
      return <rect x="20" y="22" width="60" height="60" rx="20" fill={fill} />;
    case "hex":
      return (
        <path
          d="M50 20 L77 35.5 V66.5 L50 82 L23 66.5 V35.5Z"
          fill={fill}
          stroke={fill}
          strokeWidth="7"
          {...round}
        />
      );
    case "drop":
      return (
        <path
          d="M50 16 C62 34 80 44 80 60 C80 76 66 84 50 84 C34 84 20 76 20 60 C20 44 38 34 50 16Z"
          fill={fill}
        />
      );
    case "triangle":
      return <path d="M50 22 L80 76 H20Z" fill={fill} stroke={fill} strokeWidth="12" {...round} />;
    case "diamond":
      return (
        <path
          d="M50 18 L82 52 L50 86 L18 52Z"
          fill={fill}
          stroke={fill}
          strokeWidth="8"
          {...round}
        />
      );
    case "pill":
      return <rect x="14" y="32" width="72" height="42" rx="21" fill={fill} />;
    case "tall":
      return <rect x="28" y="16" width="44" height="70" rx="22" fill={fill} />;
    case "flower":
      return (
        <>
          {flowerPetals.map((petal) => (
            <circle key={`${petal.x}-${petal.y}`} cx={petal.x} cy={petal.y} r="14" fill={fill} />
          ))}
          <circle cx="50" cy="52" r="22" fill={fill} />
        </>
      );
    case "shield":
      return (
        <path
          d="M24 24 H76 V50 C76 68 62 80 50 84 C38 80 24 68 24 50Z"
          fill={fill}
          stroke={fill}
          strokeWidth="6"
          {...round}
        />
      );
    default:
      return (
        <path
          d="M38 20 H62 L80 38 V62 L62 80 H38 L20 62 V38Z"
          fill={fill}
          stroke={fill}
          strokeWidth="6"
          {...round}
        />
      );
  }
}

function sparkPath(x: number, y: number) {
  return `M${x} ${y - 7} Q${x} ${y} ${x + 7} ${y} Q${x} ${y} ${x} ${y + 7} Q${x} ${y} ${x - 7} ${y} Q${x} ${y} ${x} ${y - 7}Z`;
}

function Eyes({
  eyes,
  y,
  spread,
  ink,
}: {
  eyes: MascotEyes;
  y: number;
  spread: number;
  ink: string;
}): ReactNode {
  const left = 50 - spread;
  const right = 50 + spread;
  const line = { stroke: ink, strokeWidth: 4, fill: "none", ...round };
  switch (eyes) {
    case "dot":
      return (
        <>
          <circle cx={left} cy={y} r="5" fill={ink} />
          <circle cx={right} cy={y} r="5" fill={ink} />
        </>
      );
    case "happy":
      return (
        <path d={`M${left - 6} ${y + 2} q6 -8 12 0 M${right - 6} ${y + 2} q6 -8 12 0`} {...line} />
      );
    case "wink":
      return (
        <>
          <circle cx={left} cy={y} r="5" fill={ink} />
          <path d={`M${right - 6} ${y} h12`} {...line} />
        </>
      );
    case "line":
      return <path d={`M${left - 5} ${y} h10 M${right - 5} ${y} h10`} {...line} />;
    case "big":
      return (
        <>
          <circle cx={left} cy={y} r="7.5" fill={ink} />
          <circle cx={left + 2.3} cy={y - 2.3} r="2.3" fill={bodyColor} />
          <circle cx={right} cy={y} r="7.5" fill={ink} />
          <circle cx={right + 2.3} cy={y - 2.3} r="2.3" fill={bodyColor} />
        </>
      );
    case "sleepy":
      return (
        <path d={`M${left - 6} ${y - 1} q6 7 12 0 M${right - 6} ${y - 1} q6 7 12 0`} {...line} />
      );
    case "oval":
      return (
        <>
          <ellipse cx={left} cy={y} rx="3.6" ry="6.5" fill={ink} />
          <ellipse cx={right} cy={y} rx="3.6" ry="6.5" fill={ink} />
        </>
      );
    case "spark":
      return (
        <>
          <path d={sparkPath(left, y)} fill={ink} />
          <path d={sparkPath(right, y)} fill={ink} />
        </>
      );
    default:
      return (
        <>
          <circle cx={left} cy={y} r="8" fill="none" stroke={ink} strokeWidth="3.5" />
          <circle cx={right} cy={y} r="8" fill="none" stroke={ink} strokeWidth="3.5" />
          <path d={`M${left + 8} ${y} H${right - 8}`} stroke={ink} strokeWidth="3.5" />
          <circle cx={left} cy={y} r="2.8" fill={ink} />
          <circle cx={right} cy={y} r="2.8" fill={ink} />
        </>
      );
  }
}

function Mouth({ mouth, y, ink }: { mouth: MascotMouth; y: number; ink: string }): ReactNode {
  const line = { stroke: ink, fill: "none", ...round };
  switch (mouth) {
    case "smile":
      return <path d={`M43 ${y} q7 7 14 0`} strokeWidth="4" {...line} />;
    case "open":
      return <path d={`M42 ${y - 2} q8 12 16 0z`} fill={ink} />;
    case "flat":
      return <path d={`M45 ${y} h10`} strokeWidth="4" {...line} />;
    case "o":
      return <circle cx="50" cy={y} r="3.5" fill={ink} />;
    case "grin":
      return (
        <>
          <path d={`M39 ${y - 3} h22 q0 11 -11 11 q-11 0 -11 -11z`} fill={ink} />
          <path d={`M41 ${y - 1} h18`} stroke={bodyColor} strokeWidth="2.5" />
        </>
      );
    case "cat":
      return <path d={`M42 ${y} q4 5 8 0 q4 5 8 0`} strokeWidth="3.5" {...line} />;
    default:
      return null;
  }
}

const faceHeights: Partial<Record<MascotShape, { eyes: number; mouth: number }>> = {
  triangle: { eyes: 58, mouth: 69 },
  pill: { eyes: 50, mouth: 62 },
  drop: { eyes: 56, mouth: 68 },
  tall: { eyes: 44, mouth: 58 },
  shield: { eyes: 48, mouth: 62 },
  diamond: { eyes: 50, mouth: 63 },
};

export function MascotArt({ mascot, className }: { mascot: Mascot; className?: string }) {
  const tile = mascotTileColors[mascot.color];
  const face = faceHeights[mascot.shape] ?? { eyes: 50, mouth: 63 };
  const spread = mascot.shape === "triangle" || mascot.shape === "tall" ? 9 : 11;
  return (
    <svg
      aria-hidden="true"
      data-slot="bot-picture"
      viewBox="0 0 100 100"
      className={cn("size-8 shrink-0 select-none", className)}
    >
      <rect width="100" height="100" rx="22" fill={tile} />
      <Body shape={mascot.shape} fill={bodyColor} />
      <Eyes eyes={mascot.eyes} y={face.eyes} spread={spread} ink={tile} />
      <Mouth mouth={mascot.mouth} y={face.mouth} ink={tile} />
    </svg>
  );
}
