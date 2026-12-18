import type { StatusBadge } from "~/features/tasks/status-look";

const ink = "var(--status-glyph)";

export function StatusBadgeGlyph({ badge }: { badge: StatusBadge }) {
  switch (badge) {
    case "arc":
      return (
        <path
          className="status-spin"
          d="M50 30 a20 20 0 1 1 -20 20"
          stroke={ink}
          strokeWidth="12"
          fill="none"
          strokeLinecap="round"
        />
      );
    case "alert":
      return (
        <>
          <rect x="44" y="24" width="12" height="34" rx="6" fill={ink} />
          <circle cx="50" cy="72" r="7" fill={ink} />
        </>
      );
    case "sparkle":
      return <path d="M50 22 Q54 46 78 50 Q54 54 50 78 Q46 54 22 50 Q46 46 50 22Z" fill={ink} />;
    case "pause":
      return (
        <>
          <rect x="34" y="30" width="11" height="40" rx="4" fill={ink} />
          <rect x="55" y="30" width="11" height="40" rx="4" fill={ink} />
        </>
      );
    case "check":
      return (
        <path
          d="M30 52 l13 13 l27 -28"
          stroke={ink}
          strokeWidth="12"
          fill="none"
          strokeLinecap="round"
          strokeLinejoin="round"
        />
      );
    case "minus":
      return <rect x="28" y="44" width="44" height="12" rx="6" fill={ink} />;
    default:
      return (
        <>
          <circle cx="29" cy="50" r="8" fill={ink} />
          <circle cx="50" cy="50" r="8" fill={ink} />
          <circle cx="71" cy="50" r="8" fill={ink} />
        </>
      );
  }
}
