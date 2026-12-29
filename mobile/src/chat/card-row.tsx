import { useState } from "react";
import { Linking, TextInput, View } from "react-native";

import type { Item } from "~/api/types";
import {
  CardPending,
  ComputerCardPending,
  ItemApproval,
  ItemComputer,
  ItemConnection,
  ItemSecret,
  ItemSignIn,
  SecretCardPending,
  SecretCardUse,
} from "~/api/types";
import {
  allowChoice,
  alwaysAllowNote,
  approvalCardStatus,
  computerCardStatus,
  connectionCardStatus,
  questionCardStatus,
  secretCardStatus,
  signInCardStatus,
} from "~/features/cards/card-labels";

import {
  approveComputerRequest,
  approveSecretCard,
  rejectComputerRequest,
  rejectSecretCard,
} from "@/api/cards";
import { CardActions, CardButton, CardShell, CardStatus } from "@/chat/card-parts";
import { useCardAnswer } from "@/chat/use-card-answer";
import { ErrorLine } from "@/ui/error-line";
import { useTokenColor } from "@/ui/use-token-color";

function ApprovalCard(props: { item: Item }) {
  const card = useCardAnswer(props.item.sessionId, props.item.id);
  const status = approvalCardStatus(props.item);
  const pending = props.item.card?.state === CardPending;
  const proposal = props.item.card?.proposal === true;
  const allow = allowChoice(props.item);
  return (
    <CardShell text={props.item.text} note={alwaysAllowNote(props.item)}>
      {status ? <CardStatus status={status} /> : null}
      {pending ? (
        <CardActions>
          <CardButton
            primary
            label={allow.label}
            disabled={card.busy}
            onPress={() => card.answer(allow.answer)}
          />
          {proposal ? null : (
            <CardButton label="Deny" disabled={card.busy} onPress={() => card.answer("deny")} />
          )}
        </CardActions>
      ) : null}
      <ErrorLine message={card.error} />
    </CardShell>
  );
}

function QuestionCard(props: { item: Item }) {
  const card = useCardAnswer(props.item.sessionId, props.item.id);
  const [draft, setDraft] = useState("");
  const placeholder = useTokenColor("text-muted-foreground");
  const status = questionCardStatus(props.item);
  const pending = props.item.card?.state === CardPending;
  return (
    <CardShell text={props.item.text}>
      {status ? <CardStatus status={status} /> : null}
      {pending ? (
        <>
          <CardActions>
            {(props.item.card?.choices ?? []).map((choice) => (
              <CardButton
                key={choice}
                label={choice}
                disabled={card.busy}
                onPress={() => card.answer(choice)}
              />
            ))}
          </CardActions>
          <View className="flex-row items-center gap-2">
            <TextInput
              value={draft}
              onChangeText={setDraft}
              placeholder="Your answer"
              placeholderTextColor={placeholder}
              maxLength={2000}
              className="min-h-10 flex-1 rounded-full border border-border bg-background px-3.5 font-sans text-sm text-foreground"
            />
            <CardButton
              primary
              label="Send"
              disabled={card.busy || draft.trim() === ""}
              onPress={() => card.answer(draft.trim())}
            />
          </View>
        </>
      ) : null}
      <ErrorLine message={card.error} />
    </CardShell>
  );
}

function ComputerCard(props: { item: Item }) {
  const card = useCardAnswer(props.item.sessionId, props.item.id);
  const computer = props.item.computer;
  if (computer === undefined) return null;
  const status = computerCardStatus(computer);
  const requestId = computer.requestId;
  return (
    <CardShell text={props.item.text}>
      {status ? <CardStatus status={status} /> : null}
      {computer.state === ComputerCardPending ? (
        <CardActions>
          <CardButton
            primary
            label="Approve"
            disabled={card.busy}
            onPress={() => void card.run(() => approveComputerRequest(card.connection, requestId))}
          />
          <CardButton
            label="Reject"
            disabled={card.busy}
            onPress={() => void card.run(() => rejectComputerRequest(card.connection, requestId))}
          />
        </CardActions>
      ) : null}
      <ErrorLine message={card.error} />
    </CardShell>
  );
}

function SecretCard(props: { item: Item }) {
  const card = useCardAnswer(props.item.sessionId, props.item.id);
  const secret = props.item.secret;
  if (secret === undefined) return null;
  const status = secretCardStatus(secret);
  const pending = secret.state === SecretCardPending;
  const itemId = props.item.id;
  return (
    <CardShell text={props.item.text}>
      {status ? <CardStatus status={status} /> : null}
      {pending && secret.action === SecretCardUse ? (
        <CardActions>
          <CardButton
            primary
            label="Allow"
            disabled={card.busy}
            onPress={() => void card.run(() => approveSecretCard(card.connection, itemId, false))}
          />
          <CardButton
            label="Always allow"
            disabled={card.busy}
            onPress={() => void card.run(() => approveSecretCard(card.connection, itemId, true))}
          />
          <CardButton
            label="Reject"
            disabled={card.busy}
            onPress={() => void card.run(() => rejectSecretCard(card.connection, itemId))}
          />
        </CardActions>
      ) : null}
      {pending && secret.action !== SecretCardUse ? (
        <CardStatus
          status={{ kind: "answered", text: "Fill this in on the desktop or in the browser." }}
        />
      ) : null}
      <ErrorLine message={card.error} />
    </CardShell>
  );
}

function SignInCard(props: { item: Item }) {
  const card = useCardAnswer(props.item.sessionId, props.item.id);
  const status = signInCardStatus(props.item.card?.state);
  const link = props.item.card?.signIn;
  return (
    <CardShell text={props.item.text}>
      {status ? <CardStatus status={status} /> : null}
      {status === null ? (
        <CardActions>
          {link ? (
            <CardButton label="Open sign-in" onPress={() => void Linking.openURL(link.url)} />
          ) : null}
          <CardButton
            primary
            label="Done"
            disabled={card.busy}
            onPress={() => card.answer("done")}
          />
          <CardButton label="Skip" disabled={card.busy} onPress={() => card.answer("skip")} />
        </CardActions>
      ) : null}
      <ErrorLine message={card.error} />
    </CardShell>
  );
}

function ConnectionCard(props: { item: Item }) {
  const state = props.item.connection?.state ?? "";
  const status = connectionCardStatus(state);
  return (
    <CardShell text={props.item.text}>
      <CardStatus
        status={
          status ?? { kind: "answered", text: "Answer this on the desktop or in the browser." }
        }
      />
    </CardShell>
  );
}

export function CardRow(props: { item: Item }) {
  if (props.item.kind === ItemApproval) return <ApprovalCard item={props.item} />;
  if (props.item.kind === ItemComputer) return <ComputerCard item={props.item} />;
  if (props.item.kind === ItemSecret) return <SecretCard item={props.item} />;
  if (props.item.kind === ItemSignIn) return <SignInCard item={props.item} />;
  if (props.item.kind === ItemConnection) return <ConnectionCard item={props.item} />;
  return <QuestionCard item={props.item} />;
}
