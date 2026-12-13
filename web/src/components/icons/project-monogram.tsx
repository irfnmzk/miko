import { deriveProjectIdentity, projectIconColorClassName } from "~/lib/project-identity";
import { cn } from "~/lib/utils";

const monogramSegmenter = new Intl.Segmenter(undefined, { granularity: "grapheme" });

function graphemeCount(text: string): number {
  return Array.from(monogramSegmenter.segment(text)).length;
}

export function ProjectMonogram({
  projectName,
  className,
}: {
  projectName: string;
  className?: string;
}) {
  const identity = deriveProjectIdentity(projectName);
  return (
    <span
      aria-hidden="true"
      data-slot="project-monogram"
      className={cn("inline-flex size-4 shrink-0 items-center justify-center", className)}
    >
      <svg
        viewBox="0 0 16 16"
        className={cn(
          "size-full overflow-hidden rounded-[25%] font-mono select-none",
          projectIconColorClassName(identity.color),
        )}
        style={{ backgroundColor: "color-mix(in srgb, currentColor 14%, transparent)" }}
      >
        <text
          x="8"
          y="10.8"
          textAnchor="middle"
          fill="currentColor"
          className="font-mono"
          fontSize="8.25"
          fontWeight="700"
          textLength={graphemeCount(identity.monogram) === 1 ? 6 : 12}
          lengthAdjust="spacingAndGlyphs"
          textRendering="geometricPrecision"
        >
          {identity.monogram}
        </text>
      </svg>
    </span>
  );
}
