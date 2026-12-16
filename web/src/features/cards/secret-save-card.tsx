import { KeyRoundIcon } from "lucide-react";

import type { Item, SecretCard } from "~/api/types";
import { SecretCardPending } from "~/api/types";
import { cardButtonClassName } from "~/features/cards/card-button-classes";
import { CardActions } from "~/features/cards/card-actions";
import { CardButton } from "~/features/cards/card-button";
import { secretCardStatus } from "~/features/cards/card-labels";
import { CardShell } from "~/features/cards/card-shell";
import { CardStatus } from "~/features/cards/card-status";
import { CardWaiting } from "~/features/cards/card-waiting";
import { useSecretSaveForm } from "~/features/cards/use-secret-save-form";
import { useWaitingForOwner } from "~/features/cards/use-waiting-for-owner";
import { SecretFieldList } from "~/features/vault/secret-field-list";

export function SecretSaveCard({ card, secret }: { card: Item; secret: SecretCard }) {
  const form = useSecretSaveForm(card, secret);
  const waiting = useWaitingForOwner(secret.botId);
  const pending = secret.state === SecretCardPending;
  const status = secretCardStatus(secret);
  const answerable = pending && waiting === null;

  return (
    <CardShell
      label={pending ? "Secret form" : "Settled secret form"}
      kind="secret"
      text={card.text}
      botId={secret.botId}
      sessionId={card.sessionId}
      settled={!pending}
      wide={answerable}
      icon={<KeyRoundIcon aria-hidden className="size-4 shrink-0 text-muted-foreground" />}
      trailing={
        pending && waiting !== null ? (
          <CardWaiting text={waiting} />
        ) : status ? (
          <CardStatus inline kind={status.kind} text={status.text} />
        ) : undefined
      }
    >
      {answerable ? (
        <form
          onSubmit={form.submit}
          autoComplete="off"
          className="flex w-full min-w-64 flex-col gap-3"
        >
          <SecretFieldList fields={form.fields} showLogin={false} />
          {form.problem ? (
            <p role="alert" className="text-xs text-destructive-foreground">
              {form.problem}
            </p>
          ) : null}
          <CardActions stacked>
            <CardButton disabled={form.busy} onClick={form.close}>
              Close
            </CardButton>
            <button type="submit" disabled={form.busy} className={cardButtonClassName(true)}>
              Save
            </button>
          </CardActions>
        </form>
      ) : null}
    </CardShell>
  );
}
