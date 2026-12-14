import { CircleHelpIcon, ShieldCheckIcon } from "lucide-react";

import type { Item } from "~/api/types";
import { ItemApproval } from "~/api/types";
import { WorkLogRow } from "~/features/chat/work-log-row";
import { settledCardLabel } from "~/features/cards/card-labels";

export function SettledCardRow({ card }: { card: Item }) {
  const KindIcon = card.kind === ItemApproval ? ShieldCheckIcon : CircleHelpIcon;
  return (
    <WorkLogRow
      wrapLabel
      icon={
        <span className="flex size-4 items-center justify-center text-icon-muted">
          <KindIcon aria-hidden className="block size-4 shrink-0 stroke-2" />
        </span>
      }
      label={<span className="wrap-anywhere">{settledCardLabel(card)}</span>}
    />
  );
}
