import type { WaitingItem } from "~/api/types";
import { DetailsSection } from "~/features/bots/details-section";
import { NeedsYouRow } from "~/features/needs-you/needs-you-row";
import { useNeedsYouActions } from "~/features/needs-you/use-needs-you-actions";

export function NeedsYouSection({
  waiting,
  botId,
  showGroup,
}: {
  waiting: WaitingItem[];
  botId: string | null;
  showGroup: boolean;
}) {
  const actions = useNeedsYouActions(botId);
  if (waiting.length === 0) return null;

  return (
    <DetailsSection title="Needs you">
      <ul className="-mx-2 flex flex-col">
        {waiting.map((item) => (
          <NeedsYouRow
            key={item.itemId}
            item={item}
            showGroup={showGroup}
            onOpen={() => actions.open(item)}
            onDismiss={() => void actions.dismiss(item)}
          />
        ))}
      </ul>
      {actions.error ? (
        <p role="alert" className="px-2 text-xs text-destructive-foreground">
          {actions.error}
        </p>
      ) : null}
    </DetailsSection>
  );
}
