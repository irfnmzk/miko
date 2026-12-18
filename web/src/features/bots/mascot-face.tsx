import type { ReactNode } from "react";

import type { MascotEyes, MascotMouth } from "~/features/bots/mascot-parts";

const bodyColor = "#ffffff";
const round = { strokeLinecap: "round", strokeLinejoin: "round" } as const;

function sparkPath(x: number, y: number) {
  return `M${x} ${y - 7} Q${x} ${y} ${x + 7} ${y} Q${x} ${y} ${x} ${y + 7} Q${x} ${y} ${x - 7} ${y} Q${x} ${y} ${x} ${y - 7}Z`;
}

export function MascotEyesArt({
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

export function MascotMouthArt({
  mouth,
  y,
  ink,
}: {
  mouth: MascotMouth;
  y: number;
  ink: string;
}): ReactNode {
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
