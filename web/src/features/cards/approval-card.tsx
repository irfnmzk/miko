import { MessagesSquareIcon, SquareTerminalIcon } from "lucide-react";

import type { Item } from "~/api/types";
import { ApprovalCardActions } from "~/features/cards/approval-card-actions";
import { allowChoice, alwaysAllowNote, approvalCardStatus } from "~/features/cards/card-labels";
import { CardShell } from "~/features/cards/card-shell";
import { CardStatus } from "~/features/cards/card-status";
import { CardButton } from "~/features/cards/card-button";
import { CardCommand } from "~/features/cards/card-command";
import { commandCardNote, commandCardTitle } from "~/features/cards/card-command-text";
import { ToolArguments } from "~/features/cards/tool-arguments";
import { ConnectionIcon } from "~/features/connections/connection-icon";
import { useBotActivityStore } from "~/state/bot-activity-store";
import { useAnswerCard } from "~/features/cards/use-answer-card";
import { CardWaiting } from "~/features/cards/card-waiting";
import { useWaitingForOwner } from "~/features/cards/use-waiting-for-owner";

function approvalIcon(card: Item) {
  if (card.card?.proposal === true) {
    return <MessagesSquareIcon aria-hidden className="size-5 shrink-0 text-muted-foreground" />;
  }
  if (card.card?.command) {
    return <SquareTerminalIcon aria-hidden className="size-5 shrink-0 text-muted-foreground" />;
  }
  const tool = card.card?.tool ?? "";
  if (tool === "") return undefined;
  return <ConnectionIcon icon={card.card?.icon ?? ""} className="size-5" />;
}

export function ApprovalCard({ card }: { card: Item }) {
  const { answering, answer } = useAnswerCard(card);
  const status = approvalCardStatus(card);
  const settled = status !== null;
  const showActivity = useBotActivityStore((state) => state.show);
  const proposal = card.card?.proposal === true;
  const waiting = useWaitingForOwner(card.card?.botId ?? "");
  const command = card.card?.command;

  return (
    <CardShell
      label={settled ? "Settled approval" : "Approval needed"}
      kind="approval"
      text={command ? commandCardTitle : card.text}
      note={command ? commandCardNote(command) : alwaysAllowNote(card)}
      settled={settled}
      icon={approvalIcon(card)}
      trailing={
        proposal && !settled && waiting === null ? (
          <CardButton primary disabled={answering} onClick={() => answer("allow")}>
            Yes
          </CardButton>
        ) : undefined
      }
    >
      {command ? <CardCommand command={command} /> : null}
      {!command && showActivity && card.card?.arguments ? (
        <ToolArguments arguments={card.card.arguments} />
      ) : null}
      {status === null ? null : <CardStatus kind={status.kind} text={status.text} />}
      {!settled && waiting !== null ? <CardWaiting text={waiting} /> : null}
      {settled || waiting !== null || proposal ? null : (
        <ApprovalCardActions allow={allowChoice(card)} answering={answering} onAnswer={answer} />
      )}
    </CardShell>
  );
}
