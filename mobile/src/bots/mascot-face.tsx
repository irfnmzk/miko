import type { ReactNode } from "react";
import { Circle, Ellipse, Path } from "react-native-svg";

import type { MascotEyes, MascotMouth } from "~/features/bots/mascot-parts";

const bodyColor = "#ffffff";
const round = { strokeLinecap: "round", strokeLinejoin: "round" } as const;

function sparkPath(x: number, y: number) {
  return `M${x} ${y - 7} Q${x} ${y} ${x + 7} ${y} Q${x} ${y} ${x} ${y + 7} Q${x} ${y} ${x - 7} ${y} Q${x} ${y} ${x} ${y - 7}Z`;
}

export function MascotEyesArt(props: {
  eyes: MascotEyes;
  y: number;
  spread: number;
  ink: string;
}): ReactNode {
  const { y, ink } = props;
  const left = 50 - props.spread;
  const right = 50 + props.spread;
  const line = { stroke: ink, strokeWidth: 4, fill: "none", ...round };
  switch (props.eyes) {
    case "dot":
      return (
        <>
          <Circle cx={left} cy={y} r={5} fill={ink} />
          <Circle cx={right} cy={y} r={5} fill={ink} />
        </>
      );
    case "happy":
      return (
        <Path d={`M${left - 6} ${y + 2} q6 -8 12 0 M${right - 6} ${y + 2} q6 -8 12 0`} {...line} />
      );
    case "wink":
      return (
        <>
          <Circle cx={left} cy={y} r={5} fill={ink} />
          <Path d={`M${right - 6} ${y} h12`} {...line} />
        </>
      );
    case "line":
      return <Path d={`M${left - 5} ${y} h10 M${right - 5} ${y} h10`} {...line} />;
    case "big":
      return (
        <>
          <Circle cx={left} cy={y} r={7.5} fill={ink} />
          <Circle cx={left + 2.3} cy={y - 2.3} r={2.3} fill={bodyColor} />
          <Circle cx={right} cy={y} r={7.5} fill={ink} />
          <Circle cx={right + 2.3} cy={y - 2.3} r={2.3} fill={bodyColor} />
        </>
      );
    case "sleepy":
      return (
        <Path d={`M${left - 6} ${y - 1} q6 7 12 0 M${right - 6} ${y - 1} q6 7 12 0`} {...line} />
      );
    case "oval":
      return (
        <>
          <Ellipse cx={left} cy={y} rx={3.6} ry={6.5} fill={ink} />
          <Ellipse cx={right} cy={y} rx={3.6} ry={6.5} fill={ink} />
        </>
      );
    case "spark":
      return (
        <>
          <Path d={sparkPath(left, y)} fill={ink} />
          <Path d={sparkPath(right, y)} fill={ink} />
        </>
      );
    default:
      return (
        <>
          <Circle cx={left} cy={y} r={8} fill="none" stroke={ink} strokeWidth={3.5} />
          <Circle cx={right} cy={y} r={8} fill="none" stroke={ink} strokeWidth={3.5} />
          <Path d={`M${left + 8} ${y} H${right - 8}`} stroke={ink} strokeWidth={3.5} />
          <Circle cx={left} cy={y} r={2.8} fill={ink} />
          <Circle cx={right} cy={y} r={2.8} fill={ink} />
        </>
      );
  }
}

export function MascotMouthArt(props: { mouth: MascotMouth; y: number; ink: string }): ReactNode {
  const { y, ink } = props;
  const line = { stroke: ink, fill: "none", ...round };
  switch (props.mouth) {
    case "smile":
      return <Path d={`M43 ${y} q7 7 14 0`} strokeWidth={4} {...line} />;
    case "open":
      return <Path d={`M42 ${y - 2} q8 12 16 0z`} fill={ink} />;
    case "flat":
      return <Path d={`M45 ${y} h10`} strokeWidth={4} {...line} />;
    case "o":
      return <Circle cx={50} cy={y} r={3.5} fill={ink} />;
    case "grin":
      return (
        <>
          <Path d={`M39 ${y - 3} h22 q0 11 -11 11 q-11 0 -11 -11z`} fill={ink} />
          <Path d={`M41 ${y - 1} h18`} stroke={bodyColor} strokeWidth={2.5} />
        </>
      );
    case "cat":
      return <Path d={`M42 ${y} q4 5 8 0 q4 5 8 0`} strokeWidth={3.5} {...line} />;
    default:
      return null;
  }
}
