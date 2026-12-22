import { cn } from "~/lib/utils";
import { useSpendLeft } from "~/features/members/use-spend-left";
import { openSettings } from "~/state/settings-store";

const levelClassNames = {
  fine: "text-muted-foreground",
  low: "text-warning-foreground",
  out: "text-destructive-foreground",
};

export function SpendLeft() {
  const left = useSpendLeft();
  if (left === null) return null;
  return (
    <button
      type="button"
      onClick={() => openSettings("account")}
      className={cn(
        "w-full cursor-pointer truncate rounded-md px-2 pb-1 text-left text-xs hover:underline",
        levelClassNames[left.level],
      )}
    >
      {left.text}
    </button>
  );
}
