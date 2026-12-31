import Svg, { Circle, Ellipse, Path, Rect } from "react-native-svg";

import { slimeFrames } from "~/features/bots/slime-outline";
import type { StatusBadge, StatusFace, StatusLook, StatusTone } from "~/features/tasks/status-look";

import { useTokenColor } from "@/ui/use-token-color";

const badgeTransform = "translate(70 52) scale(0.52)";

const toneClasses: Record<StatusTone, string> = {
  needs: "text-status-needs",
  ready: "text-status-ready",
  working: "text-status-working",
  blocked: "text-status-blocked",
  done: "text-status-done",
  todo: "text-status-done",
};

function Face(props: { face: StatusFace; ink: string; color: string }) {
  const { ink } = props;
  const line = { stroke: ink, fill: "none", strokeLinecap: "round", strokeWidth: 5.5 } as const;
  switch (props.face) {
    case "busy":
      return (
        <>
          <Circle cx={40} cy={55} r={6} fill={ink} />
          <Circle cx={60} cy={55} r={6} fill={ink} />
        </>
      );
    case "surprised":
      return (
        <>
          <Circle cx={40} cy={55} r={7} fill={ink} />
          <Circle cx={60} cy={55} r={7} fill={ink} />
          <Ellipse cx={50} cy={70} rx={4} ry={4.5} fill={ink} />
        </>
      );
    case "happy":
      return <Path d="M33 57 q7 -9 14 0 M53 57 q7 -9 14 0 M43 68 q7 7 14 0" {...line} />;
    case "flat":
      return <Path d="M34 55 h12 M54 55 h12 M44 70 h12" {...line} />;
    case "content":
      return <Path d="M33 54 q7 8 14 0 M53 54 q7 8 14 0" {...line} />;
    default:
      return (
        <>
          <Circle cx={40} cy={56} r={5} fill={props.color} />
          <Circle cx={60} cy={56} r={5} fill={props.color} />
        </>
      );
  }
}

function BadgeGlyph(props: { badge: StatusBadge; ink: string }) {
  const { ink } = props;
  const stroke = {
    stroke: ink,
    strokeWidth: 12,
    fill: "none",
    strokeLinecap: "round",
    transform: badgeTransform,
  } as const;
  switch (props.badge) {
    case "arc":
      return <Path d="M50 30 a20 20 0 1 1 -20 20" {...stroke} />;
    case "alert":
      return (
        <>
          <Rect x={44} y={24} width={12} height={34} rx={6} fill={ink} transform={badgeTransform} />
          <Circle cx={50} cy={72} r={7} fill={ink} transform={badgeTransform} />
        </>
      );
    case "sparkle":
      return (
        <Path
          d="M50 22 Q54 46 78 50 Q54 54 50 78 Q46 54 22 50 Q46 46 50 22Z"
          fill={ink}
          transform={badgeTransform}
        />
      );
    case "pause":
      return (
        <>
          <Rect x={34} y={30} width={11} height={40} rx={4} fill={ink} transform={badgeTransform} />
          <Rect x={55} y={30} width={11} height={40} rx={4} fill={ink} transform={badgeTransform} />
        </>
      );
    case "check":
      return <Path d="M30 52 l13 13 l27 -28" {...stroke} strokeLinejoin="round" />;
    case "minus":
      return (
        <Rect x={28} y={44} width={44} height={12} rx={6} fill={ink} transform={badgeTransform} />
      );
    default:
      return (
        <>
          <Circle cx={29} cy={50} r={8} fill={ink} transform={badgeTransform} />
          <Circle cx={50} cy={50} r={8} fill={ink} transform={badgeTransform} />
          <Circle cx={71} cy={50} r={8} fill={ink} transform={badgeTransform} />
        </>
      );
  }
}

export function StatusSlime(props: { look: StatusLook; width?: number; cutoutClass?: string }) {
  const { look } = props;
  const color = useTokenColor(toneClasses[look.tone]);
  const ink = useTokenColor("text-status-glyph");
  const cutout = useTokenColor(props.cutoutClass ?? "bg-sheet");
  const outline = slimeFrames("mochi")[0] ?? "";
  const width = props.width ?? 28;
  return (
    <Svg width={width} height={width * 0.75} viewBox="0 8 128 96" accessible={false}>
      {look.tone === "todo" ? (
        <Path d={outline} fill="none" stroke={color} strokeWidth={7} strokeDasharray="11 9" />
      ) : (
        <Path d={outline} fill={color} />
      )}
      <Face face={look.face} ink={ink} color={color} />
      {look.badge === null ? null : (
        <>
          <Circle
            cx={50}
            cy={50}
            r={46}
            fill={color}
            stroke={cutout}
            strokeWidth={12}
            transform={badgeTransform}
          />
          <BadgeGlyph badge={look.badge} ink={ink} />
        </>
      )}
    </Svg>
  );
}
