import type { Item } from "~/api/types";
import { ComputerAwake, ComputerOnPC, TakeoverDone, TakeoverSkipped } from "~/api/types";
import { CardActions } from "~/features/cards/card-actions";
import { CardButton } from "~/features/cards/card-button";
import { CardShell } from "~/features/cards/card-shell";
import { CardStatus } from "~/features/cards/card-status";
import { CardWaiting } from "~/features/cards/card-waiting";
import { useWaitingForOwner } from "~/features/cards/use-waiting-for-owner";
import { BotComputerPreview } from "~/features/computer/bot-computer-preview";
import { isPendingTakeover, settledTakeoverLabel } from "~/features/computer/pending-takeover";
import { useAnswerTakeover } from "~/features/computer/use-answer-takeover";
import { openBotComputer } from "~/state/bot-computer-store";
import { useBot, useBotOfSession } from "~/state/bots-store";

export function TakeoverCard({ item }: { item: Item }) {
  const botId = item.takeover?.botId ?? "";
  const owner = useBot(botId);
  const chatBot = useBotOfSession(item.sessionId);
  const bot = botId === "" ? chatBot : owner;
  const { answering, answer } = useAnswerTakeover(item);
  const pending = isPendingTakeover(item);
  const status = settledTakeoverLabel(item);
  const waiting = useWaitingForOwner(bot?.id ?? "");
  const answerable = pending && waiting === null;

  return (
    <CardShell
      label={pending ? "Your bot needs you on its computer" : "Computer request"}
      kind="takeover"
      text={item.text}
      botId={botId}
      sessionId={item.sessionId}
      settled={!pending}
    >
      {pending && waiting !== null ? <CardWaiting text={waiting} /> : null}
      {answerable && bot ? (
        <div className="w-80 max-w-full">
          <BotComputerPreview bot={bot} />
        </div>
      ) : null}
      {answerable ? (
        <CardActions>
          {bot?.computer === ComputerAwake || bot?.computer === ComputerOnPC ? (
            <CardButton primary disabled={false} onClick={() => openBotComputer(bot.id, true)}>
              Take control
            </CardButton>
          ) : null}
          <CardButton disabled={answering} onClick={() => void answer(TakeoverDone)}>
            I’m done
          </CardButton>
          <CardButton disabled={answering} onClick={() => void answer(TakeoverSkipped)}>
            Skip
          </CardButton>
        </CardActions>
      ) : null}
      {pending ? null : (
        <CardStatus kind={status === "Done" ? "positive" : "negative"} text={status} />
      )}
    </CardShell>
  );
}
