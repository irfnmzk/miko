import type { Item } from "~/api/types";
import { CardActions } from "~/features/cards/card-actions";
import { CardButton } from "~/features/cards/card-button";
import { chosenApproval } from "~/features/cards/card-labels";
import { CardShell } from "~/features/cards/card-shell";
import { CardStatus } from "~/features/cards/card-status";
import { ToolArguments } from "~/features/cards/tool-arguments";
import { ConnectionIcon } from "~/features/connections/connection-icon";
import { useBotActivityStore } from "~/state/bot-activity-store";
import { useAnswerCard } from "~/features/cards/use-answer-card";
import { CardWaiting } from "~/features/cards/card-waiting";
import { useWaitingForOwner } from "~/features/cards/use-waiting-for-owner";

export function ApprovalCard({ card }: { card: Item }) {
  const { answering, answer } = useAnswerCard(card);
  const chosen = chosenApproval(card);
  const settled = chosen !== null;
  const showActivity = useBotActivityStore((state) => state.show);
  const tool = card.card?.tool ?? "";
  const waiting = useWaitingForOwner(card.card?.botId ?? "");

  return (
    <CardShell
      label={settled ? "Settled approval" : "Approval needed"}
      kind="approval"
      text={card.text}
      botId={card.card?.botId ?? ""}
      sessionId={card.sessionId}
      settled={settled}
      icon={
        tool !== "" ? <ConnectionIcon icon={card.card?.icon ?? ""} className="size-5" /> : undefined
      }
    >
      {showActivity && card.card?.arguments ? (
        <ToolArguments arguments={card.card.arguments} />
      ) : null}
      {chosen === "allow" ? <CardStatus kind="positive" text="Allowed" /> : null}
      {chosen === "deny" ? <CardStatus kind="negative" text="Denied" /> : null}
      {!settled && waiting !== null ? <CardWaiting text={waiting} /> : null}
      {settled || waiting !== null ? null : (
        <CardActions>
          <CardButton primary disabled={answering} onClick={() => answer("allow")}>
            Allow
          </CardButton>
          <CardButton disabled={answering} onClick={() => answer("deny")}>
            Deny
          </CardButton>
        </CardActions>
      )}
    </CardShell>
  );
}
