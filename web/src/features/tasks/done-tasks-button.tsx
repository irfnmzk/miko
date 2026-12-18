import { ChevronRightIcon } from "lucide-react";

export function DoneTasksButton({ count, onClick }: { count: number; onClick: () => void }) {
  return (
    <button
      type="button"
      onClick={onClick}
      className="flex w-full cursor-pointer items-center gap-1.5 rounded-md px-2 py-1.5 text-left text-label text-muted-foreground outline-none hover:bg-accent hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring"
    >
      {count === 0 ? (
        "All tasks"
      ) : (
        <>
          Done <span className="tabular-nums">· {count}</span>
        </>
      )}
      <ChevronRightIcon aria-hidden className="size-3.5" />
    </button>
  );
}
