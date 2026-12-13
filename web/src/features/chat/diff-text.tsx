import type { Diff } from "~/api/types";
import { type DiffLine, diffLineCounts, diffLines } from "~/features/chat/diff-lines";
import { monoClassName } from "~/features/chat/work-log-classes";
import { cn } from "~/lib/utils";

const lineClassNames: Record<DiffLine["kind"], string> = {
  context: "text-muted-foreground",
  deletion: "text-diff-deletion-foreground",
  addition: "text-diff-addition-foreground",
};

const linePrefixes: Record<DiffLine["kind"], string> = {
  context: " ",
  deletion: "-",
  addition: "+",
};

export function DiffText({ diff }: { diff: Diff }) {
  const lines = diffLines(diff);
  const counts = diffLineCounts(lines);
  return (
    <div className="space-y-1">
      <div className="flex items-baseline gap-2">
        <span className={cn("min-w-0 wrap-anywhere text-foreground", monoClassName)}>
          {diff.path}
        </span>
        <span
          className="shrink-0"
          role="group"
          aria-label={`${counts.additions} additions, ${counts.deletions} deletions`}
        >
          <span aria-hidden="true" className="text-diff-addition">
            +{counts.additions}
          </span>{" "}
          <span aria-hidden="true" className="text-diff-deletion">
            -{counts.deletions}
          </span>
        </span>
      </div>
      <pre className={cn("max-h-80 overflow-auto", monoClassName)}>
        {lines.map((line) => (
          <div key={line.key} className={lineClassNames[line.kind]}>
            {linePrefixes[line.kind]} {line.text}
          </div>
        ))}
      </pre>
    </div>
  );
}
