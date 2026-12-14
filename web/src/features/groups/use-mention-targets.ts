import { useMemo } from "react";

import type { MentionTarget } from "~/features/composer/composer-command-items";
import { membersOf } from "~/features/groups/group-members";
import { mentionTargetsOf } from "~/features/groups/mention-targets";
import { useBotsStore } from "~/state/bots-store";
import { useGroupOfSession } from "~/state/groups-store";

const noTargets: MentionTarget[] = [];

export function useMentionTargets(sessionId: string): MentionTarget[] {
  const group = useGroupOfSession(sessionId);
  const bots = useBotsStore((state) => state.bots);
  return useMemo(
    () => (group === null ? noTargets : mentionTargetsOf(membersOf(group, bots))),
    [group, bots],
  );
}
