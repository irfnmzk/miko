import type { ClaudeLimit } from "~/api/types";
import { CreditsBar } from "~/features/harnesses/kiro/credits-bar";
import { limitLine, limitName } from "~/features/harnesses/claude/limit-text";

export function ClaudeLimitRow({ limit }: { limit: ClaudeLimit }) {
  const name = limitName(limit.kind);
  return (
    <li className="flex flex-col gap-2 px-4 py-3">
      <span className="truncate text-sm font-medium text-foreground">{name}</span>
      <div className="flex items-center gap-3">
        <CreditsBar label={`${name} used`} percent={limit.percent} />
        <span className="shrink-0 text-xs text-muted-foreground tabular-nums">
          {limitLine(limit)}
        </span>
      </div>
    </li>
  );
}
