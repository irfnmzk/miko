import { allowProposal, connectProposal, describeError, dismissProposal } from "~/api/client";
import type { Item } from "~/api/types";
import { ConnectionAuthOAuth, ConnectionCardAccess, ConnectionCardPending } from "~/api/types";
import { CardActions } from "~/features/cards/card-actions";
import { CardButton } from "~/features/cards/card-button";
import { connectionCardStatus } from "~/features/cards/card-labels";
import { CardShell } from "~/features/cards/card-shell";
import { CardStatus } from "~/features/cards/card-status";
import { ConnectionIcon } from "~/features/connections/connection-icon";
import { useSignIn } from "~/features/connections/use-sign-in";
import { CardWaiting } from "~/features/cards/card-waiting";
import { useWaitingForOwner } from "~/features/cards/use-waiting-for-owner";
import { setSessionError } from "~/state/sessions-store";

export function ConnectionCard({ card }: { card: Item }) {
  const connection = card.connection;
  const signIn = useSignIn();
  const waiting = useWaitingForOwner(connection?.botId ?? "");
  if (connection === undefined) return null;
  const pending = connection.state === ConnectionCardPending;
  const access = connection.kind === ConnectionCardAccess;
  const status = connectionCardStatus(connection.state);

  async function act(action: () => Promise<void>) {
    try {
      await action();
    } catch (error) {
      setSessionError(card.sessionId, describeError(error, "Could not answer the card."));
    }
  }

  function connect() {
    if (connection === undefined) return;
    const opensTab = connection.authKind === ConnectionAuthOAuth;
    void signIn.run(() => connectProposal(connection.proposalId), opensTab);
  }

  return (
    <CardShell
      label={pending ? "Connection request" : "Settled connection request"}
      kind="connection"
      text={card.text}
      botId={connection.botId}
      sessionId={card.sessionId}
      settled={!pending}
      icon={<ConnectionIcon icon={connection.icon} className="size-5" />}
      note={connection.domain}
      trailing={
        pending && waiting !== null ? (
          <CardWaiting text={waiting} />
        ) : pending ? (
          <CardActions>
            <CardButton
              disabled={signIn.phase === "working"}
              onClick={() => void act(() => dismissProposal(connection.proposalId))}
            >
              {access ? "Deny" : "Not now"}
            </CardButton>
            {access ? (
              <CardButton
                primary
                disabled={signIn.busy}
                onClick={() => void act(() => allowProposal(connection.proposalId))}
              >
                Allow
              </CardButton>
            ) : (
              <CardButton primary disabled={signIn.busy} onClick={connect}>
                Connect
              </CardButton>
            )}
          </CardActions>
        ) : status ? (
          <CardStatus inline kind={status.kind} text={status.text} />
        ) : undefined
      }
    >
      {pending && signIn.phase === "waiting" ? (
        <CardStatus kind="answered" text="Waiting for sign-in…" />
      ) : null}
      {signIn.error ? <CardStatus kind="negative" text={signIn.error} /> : null}
    </CardShell>
  );
}
