import type { StatusFace as Face } from "~/features/tasks/status-look";

const ink = "var(--status-glyph)";
const line = { stroke: ink, fill: "none", strokeLinecap: "round", strokeWidth: 5.5 } as const;

export function StatusFace({ face, color }: { face: Face; color: string }) {
  switch (face) {
    case "busy":
      return (
        <g className="mascot-glance">
          <circle cx="40" cy="55" r="6" fill={ink} />
          <circle cx="60" cy="55" r="6" fill={ink} />
        </g>
      );
    case "surprised":
      return (
        <>
          <circle cx="40" cy="55" r="7" fill={ink} />
          <circle cx="60" cy="55" r="7" fill={ink} />
          <ellipse cx="50" cy="70" rx="4" ry="4.5" fill={ink} />
        </>
      );
    case "happy":
      return <path d="M33 57 q7 -9 14 0 M53 57 q7 -9 14 0 M43 68 q7 7 14 0" {...line} />;
    case "flat":
      return <path d="M34 55 h12 M54 55 h12 M44 70 h12" {...line} />;
    case "content":
      return <path d="M33 54 q7 8 14 0 M53 54 q7 8 14 0" {...line} />;
    default:
      return (
        <>
          <circle cx="40" cy="56" r="5" fill={color} />
          <circle cx="60" cy="56" r="5" fill={color} />
        </>
      );
  }
}
