import { cn } from "~/lib/utils";
import { useCreditsLeft } from "~/features/members/use-credits-left";
import { openSettings } from "~/state/settings-store";

const levelClassNames = {
  fine: "text-muted-foreground",
  low: "text-warning-foreground",
  out: "text-destructive-foreground",
};

export function CreditsLeft() {
  const credits = useCreditsLeft();
  if (credits === null) return null;
  return (
    <button
      type="button"
      onClick={() => openSettings("account")}
      className={cn(
        "w-full cursor-pointer truncate rounded-md px-2 pb-1 text-left text-xs hover:underline",
        levelClassNames[credits.level],
      )}
    >
      {credits.text}
    </button>
  );
}
