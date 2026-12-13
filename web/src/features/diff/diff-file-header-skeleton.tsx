import { Skeleton } from "~/components/ui/skeleton";

export type SkeletonWidth = "short" | "medium" | "long";

const titleClassNames: Record<SkeletonWidth, string> = {
  short: "h-3 w-2/5 max-w-52",
  medium: "h-3 w-1/2 max-w-64",
  long: "h-3 w-3/5 max-w-72",
};

export function DiffFileHeaderSkeleton({ titleWidth }: { titleWidth: SkeletonWidth }) {
  return (
    <div className="flex h-8 items-center gap-2 px-2 pr-3">
      <div className="flex size-5 shrink-0 items-center justify-center">
        <Skeleton className="size-2.5" />
      </div>
      <Skeleton className="size-5 shrink-0" />
      <Skeleton shape="pill" className={titleClassNames[titleWidth]} />
      <div className="ml-auto flex shrink-0 items-center gap-2">
        <Skeleton shape="pill" className="h-3 w-5" />
        <Skeleton shape="pill" className="h-3 w-5" />
      </div>
    </div>
  );
}
