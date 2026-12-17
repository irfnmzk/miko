import { ArrowUpIcon } from "lucide-react";

import type { Item } from "~/api/types";
import { CardActions } from "~/features/cards/card-actions";
import { CardButton } from "~/features/cards/card-button";
import { isPendingCard, questionCardStatus } from "~/features/cards/card-labels";
import { CardShell } from "~/features/cards/card-shell";
import { CardStatus } from "~/features/cards/card-status";
import { useQuestionAnswer } from "~/features/cards/use-question-answer";

export function QuestionCard({ card }: { card: Item }) {
  const question = useQuestionAnswer(card);
  const status = questionCardStatus(card);
  const settled = !isPendingCard(card);
  const choices = settled ? [] : (card.card?.choices ?? []);

  return (
    <CardShell
      label={settled ? "Answered question" : "Question"}
      kind="question"
      text={card.text}
      botId={card.card?.botId ?? ""}
      sessionId={card.sessionId}
      settled={settled}
    >
      {status ? <CardStatus kind={status.kind} text={status.text} /> : null}
      {choices.length > 0 ? (
        <CardActions>
          {choices.map((choice) => (
            <CardButton
              key={choice}
              selected={question.selected === choice}
              disabled={question.answering}
              onClick={() => question.choose(choice)}
            >
              {choice}
            </CardButton>
          ))}
          {question.writing ? null : (
            <CardButton disabled={question.answering} onClick={question.startWriting}>
              Something else…
            </CardButton>
          )}
        </CardActions>
      ) : null}
      {!settled && question.writing ? (
        <form
          onSubmit={question.submit}
          className="flex w-full min-w-56 min-h-10 items-center gap-2 rounded-full border border-border bg-background ps-3.5 pe-1 focus-within:ring-2 focus-within:ring-ring"
        >
          <input
            autoFocus={choices.length > 0}
            aria-label="Your answer"
            placeholder="Your answer"
            maxLength={2000}
            value={question.draft}
            onChange={(event) => question.setDraft(event.currentTarget.value)}
            className="min-w-0 flex-1 bg-transparent py-2 text-base text-foreground outline-none placeholder:text-muted-foreground sm:text-sm"
          />
          <button
            type="submit"
            aria-label="Send answer"
            disabled={!question.canSend}
            className="flex size-8 shrink-0 cursor-pointer items-center justify-center rounded-full bg-foreground text-background outline-none focus-visible:ring-2 focus-visible:ring-ring disabled:pointer-events-none disabled:opacity-30"
          >
            <ArrowUpIcon className="size-4" />
          </button>
        </form>
      ) : null}
    </CardShell>
  );
}
