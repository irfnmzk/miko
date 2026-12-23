import { useNavigation } from "@react-navigation/native";
import type { NativeStackNavigationProp } from "@react-navigation/native-stack";

import type { Item } from "~/api/types";
import { TakeoverDone, TakeoverSkipped } from "~/api/types";
import { isPendingTakeover, settledTakeoverLabel } from "~/features/computer/pending-takeover";

import { answerTakeover } from "@/api/endpoints";
import { CardActions, CardButton, CardShell, CardStatus } from "@/chat/card-parts";
import { useCardAnswer } from "@/chat/use-card-answer";
import type { Routes } from "@/navigation/routes";
import { ErrorLine } from "@/ui/error-line";

type Navigation = NativeStackNavigationProp<Routes, "Chat">;

export function TakeoverRow(props: { item: Item; botName: string }) {
  const navigation = useNavigation<Navigation>();
  const card = useCardAnswer(props.item.sessionId, props.item.id);
  const pending = isPendingTakeover(props.item);
  const botId = props.item.takeover?.botId ?? "";
  const answer = (value: string) =>
    void card.run(() =>
      answerTakeover(card.connection, props.item.sessionId, props.item.id, value),
    );
  return (
    <CardShell text={props.item.text}>
      {pending ? (
        <CardActions>
          <CardButton
            primary
            label="Open screen"
            onPress={() =>
              navigation.navigate("Screen", {
                server: card.connection.server,
                botId,
                name: props.botName,
              })
            }
          />
          <CardButton label="I'm done" disabled={card.busy} onPress={() => answer(TakeoverDone)} />
          <CardButton label="Skip" disabled={card.busy} onPress={() => answer(TakeoverSkipped)} />
        </CardActions>
      ) : (
        <CardStatus
          status={{
            kind: settledTakeoverLabel(props.item) === "Done" ? "positive" : "negative",
            text: settledTakeoverLabel(props.item),
          }}
        />
      )}
      <ErrorLine message={card.error} />
    </CardShell>
  );
}
