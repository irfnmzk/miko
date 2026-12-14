import { ArrowUpIcon } from "lucide-react";

import type { Item } from "~/api/types";
import { CardHeading } from "~/features/cards/card-heading";
import { CardShell } from "~/features/cards/card-shell";
import { CardText } from "~/features/cards/card-text";
import { ChoiceRow } from "~/features/cards/choice-row";
import { useQuestionAnswer } from "~/features/cards/use-question-answer";

export function QuestionCard({ card }: { card: Item }) {
  const question = useQuestionAnswer(card);
  const choices = card.card?.choices ?? [];

  return (
    <CardShell label="Question" kind="question">
      <CardHeading botId={card.card?.botId ?? ""} />
      <CardText title={card.text} />
      {choices.length > 0 ? (
        <div className="flex flex-col gap-1.5">
          {choices.map((choice) => (
            <ChoiceRow
              key={choice}
              label={choice}
              selected={question.selected === choice}
              disabled={question.answering}
              onSelect={() => question.choose(choice)}
            />
          ))}
          {question.writing ? null : (
            <ChoiceRow
              label="Something else…"
              selected={false}
              disabled={question.answering}
              onSelect={question.startWriting}
            />
          )}
        </div>
      ) : null}
      {question.writing ? (
        <form
          onSubmit={question.submit}
          className="flex min-h-10 items-center gap-2 rounded-xl bg-muted/60 ps-3.5 pe-1 focus-within:ring-2 focus-within:ring-ring"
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
