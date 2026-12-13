import { Skeleton } from "~/components/ui/skeleton";
import type { SkeletonWidth } from "~/features/diff/diff-file-header-skeleton";

const lineClassNames: Record<SkeletonWidth, string> = {
  short: "h-2.5 w-3/5",
  medium: "h-2.5 w-2/3",
  long: "h-2.5 w-4/5",
};

export function DiffCodeLineSkeleton({ width }: { width: SkeletonWidth }) {
  return (
    <div className="flex items-center gap-3">
      <Skeleton shape="pill" className="h-2.5 w-5 shrink-0" />
      <Skeleton shape="pill" className={lineClassNames[width]} />
    </div>
  );
}
