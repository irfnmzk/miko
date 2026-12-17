import { ChevronRightIcon } from "lucide-react";

export function ShowAllButton({ onClick }: { onClick: () => void }) {
  return (
    <li>
      <button
        type="button"
        onClick={onClick}
        className="flex w-full cursor-pointer items-center gap-1 rounded-md px-2 py-1.5 text-left text-xs text-muted-foreground outline-none hover:bg-accent hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring"
      >
        Show all
        <ChevronRightIcon aria-hidden className="size-3.5" />
      </button>
    </li>
  );
}
