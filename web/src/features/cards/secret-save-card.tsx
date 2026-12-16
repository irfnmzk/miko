import type { Item, SecretCard } from "~/api/types";
import { SecretCardPending } from "~/api/types";
import { cardButtonClassName } from "~/features/cards/card-button-classes";
import { CardActions } from "~/features/cards/card-actions";
import { CardButton } from "~/features/cards/card-button";
import { secretCardStatus } from "~/features/cards/card-labels";
import { CardShell } from "~/features/cards/card-shell";
import { CardStatus } from "~/features/cards/card-status";
import { CardWaiting } from "~/features/cards/card-waiting";
import { SecretFormFieldInput } from "~/features/cards/secret-form-field-input";
import { useSecretSaveForm } from "~/features/cards/use-secret-save-form";
import { useWaitingForOwner } from "~/features/cards/use-waiting-for-owner";

export function SecretSaveCard({ card, secret }: { card: Item; secret: SecretCard }) {
  const form = useSecretSaveForm(card, secret);
  const waiting = useWaitingForOwner(secret.botId);
  const pending = secret.state === SecretCardPending;
  const status = secretCardStatus(secret);
  const answerable = pending && waiting === null;

  return (
    <CardShell
      label={pending ? "Secure form" : "Settled secure form"}
      kind="secret"
      text={card.text}
      botId={secret.botId}
      sessionId={card.sessionId}
      settled={!pending}
      wide={answerable}
    >
      {status ? <CardStatus kind={status.kind} text={status.text} /> : null}
      {pending && waiting !== null ? <CardWaiting text={waiting} /> : null}
      {answerable ? (
        <form onSubmit={form.submit} className="flex w-full min-w-64 flex-col gap-3">
          {form.fields.map((field) => (
            <SecretFormFieldInput
              key={field.name}
              field={field}
              value={form.values[field.name] ?? ""}
              onChange={(value) => form.change(field.name, value)}
            />
          ))}
          {form.problem ? (
            <p role="alert" className="text-xs text-destructive-foreground">
              {form.problem}
            </p>
          ) : null}
          <CardActions>
            <button type="submit" disabled={form.busy} className={cardButtonClassName(true)}>
              Save
            </button>
            <CardButton disabled={form.busy} onClick={form.close}>
              Close
            </CardButton>
          </CardActions>
        </form>
      ) : null}
    </CardShell>
  );
}
