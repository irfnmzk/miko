import type { Usage } from "~/api/types";
import { CreditsBar } from "~/features/harnesses/kiro/credits-bar";
import { usedOfIncluded } from "~/features/harnesses/kiro/usage-text";

export function HostLoginRow({ usage }: { usage: Usage }) {
  return (
    <li className="flex flex-col gap-2 px-4 py-3">
      <span className="truncate text-sm font-medium text-foreground">This machine's login</span>
      {usage.available ? (
        <div className="flex items-center gap-3">
          <CreditsBar label="Credits used" percent={usage.percent} />
          <span className="shrink-0 text-xs text-muted-foreground tabular-nums">
            {usedOfIncluded(usage.used, usage.included)}
          </span>
        </div>
      ) : (
        <p className="text-xs text-muted-foreground">{usage.problem}</p>
      )}
    </li>
  );
}
