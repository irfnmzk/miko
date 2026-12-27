import { useNavigation, type RouteProp, useRoute } from "@react-navigation/native";
import { Check } from "lucide-react-native";
import { ScrollView, View } from "react-native";

import type { Computer } from "~/api/types";
import { noComputerValue } from "~/features/bots/move-text";
import { computerSize, computerStatusText } from "~/features/computers/computer-text";

import type { Routes } from "@/navigation/routes";
import { useComputerChoice } from "@/options/use-computer-choice";
import { WorkspaceSettingsAction } from "@/settings/workspace-settings-action";
import { AppText } from "@/ui/app-text";
import { ErrorLine } from "@/ui/error-line";
import { ListRow } from "@/ui/list-row";
import { ListSection } from "@/ui/list-section";
import { ScreenFrame } from "@/ui/screen-frame";
import { useTokenColor } from "@/ui/use-token-color";
import { ServerProvider } from "@/workspaces/server-context";

type Choice = ReturnType<typeof useComputerChoice>;

function computerLine(computer: Computer): string {
  return [computerStatusText(computer), computerSize(computer), computer.problem]
    .filter(Boolean)
    .join(" · ");
}

function CheckMark(props: { shown: boolean }) {
  const color = useTokenColor("text-primary");
  return props.shown ? <Check size={20} color={color} /> : <View className="size-5" />;
}

function MoveFailure(props: { choice: Choice }) {
  if (props.choice.failure === "") return null;
  return (
    <ListSection title="Move failed" footer={props.choice.failure}>
      <ListRow label="Dismiss" onPress={props.choice.dismiss} trailing={null} />
    </ListSection>
  );
}

function ComputerRows(props: { choice: Choice }) {
  const { choice } = props;
  const current = choice.bot?.computerId ?? noComputerValue;
  const choose = (computerId: string) =>
    choice.moving ? undefined : () => choice.choose(computerId);
  return (
    <ListSection title="Computer" footer={choice.progress || undefined}>
      <ListRow
        label="No computer"
        onPress={choose(noComputerValue)}
        trailing={<CheckMark shown={current === noComputerValue} />}
      />
      {choice.computers.map((computer) => (
        <ListRow
          key={computer.id}
          label={computer.name}
          description={computerLine(computer)}
          onPress={choose(computer.id)}
          trailing={<CheckMark shown={current === computer.id} />}
        />
      ))}
    </ListSection>
  );
}

function ComputerBody(props: { botId: string; server: string }) {
  const choice = useComputerChoice(props.botId);
  return (
    <ScrollView contentContainerClassName="gap-6 px-4 pt-6 pb-10">
      <ErrorLine message={choice.error} />
      <MoveFailure choice={choice} />
      <ComputerRows choice={choice} />
      <View className="gap-3 px-4">
        <AppText className="text-xs text-muted-foreground">
          On desktop, open Settings &gt; Computers to add or remove computers.
        </AppText>
        <WorkspaceSettingsAction server={props.server} />
      </View>
    </ScrollView>
  );
}

export function ComputerScreen() {
  const navigation = useNavigation();
  const { params } = useRoute<RouteProp<Routes, "Computer">>();
  return (
    <ServerProvider server={params.server}>
      <ScreenFrame title="Computer" onBack={() => navigation.goBack()}>
        <ComputerBody botId={params.botId} server={params.server} />
      </ScreenFrame>
    </ServerProvider>
  );
}
