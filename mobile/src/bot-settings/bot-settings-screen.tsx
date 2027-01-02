import { useNavigation, type RouteProp, useRoute } from "@react-navigation/native";
import type { NativeStackNavigationProp } from "@react-navigation/native-stack";
import { Cpu, EyeOff, Monitor, Pin, Trash2 } from "lucide-react-native";
import { ScrollView, View } from "react-native";

import type { Bot } from "~/api/types";
import { toMascot } from "~/features/bots/mascot-parts";
import { alwaysAllowDescription } from "~/features/vault/always-allow-description";

import { JobDescriptionRow } from "@/bot-settings/job-description-row";
import { SharingSection } from "@/bot-settings/sharing-section";
import { useAlwaysAllow } from "@/bot-settings/use-always-allow";
import { useBotSettings } from "@/bot-settings/use-bot-settings";
import { MascotArt } from "@/bots/mascot-art";
import type { Routes } from "@/navigation/routes";
import { useComposerOptions } from "@/options/use-composer-options";
import { setShowBotActivity, useBotActivityStore } from "@/settings/bot-activity-store";
import { confirm } from "@/ui/dialog";
import { ErrorLine } from "@/ui/error-line";
import { ListRow } from "@/ui/list-row";
import { ListSection } from "@/ui/list-section";
import { ScreenFrame } from "@/ui/screen-frame";
import { SwitchRow } from "@/ui/switch-row";
import { TextFieldRow } from "@/ui/text-field-row";
import { ServerProvider, useConnection } from "@/workspaces/server-context";

type Navigation = NativeStackNavigationProp<Routes>;
type Settings = ReturnType<typeof useBotSettings>;

function IdentitySection(props: { bot: Bot; settings: Settings }) {
  const navigation = useNavigation<Navigation>();
  const connection = useConnection();
  const { bot, settings } = props;
  return (
    <ListSection title="Identity">
      <ListRow
        label="Picture"
        leading={<MascotArt mascot={toMascot(bot.picture)} size={36} />}
        onPress={() =>
          navigation.navigate("BotPicture", { server: connection.server, botId: bot.id })
        }
      />
      <TextFieldRow
        key={`name:${bot.name}`}
        label="Name"
        value={bot.name}
        maxLength={60}
        required
        onSave={(name) => void settings.update({ name })}
      />
      <TextFieldRow
        key={`label:${bot.label}`}
        label="Tag"
        value={bot.label}
        placeholder="A short word, like Research"
        maxLength={30}
        onSave={(label) => void settings.update({ label })}
      />
      <JobDescriptionRow job={bot.job.text} />
    </ListSection>
  );
}

function RunsOnSection(props: { bot: Bot }) {
  const navigation = useNavigation<Navigation>();
  const connection = useConnection();
  const options = useComposerOptions(props.bot.sessionId, props.bot.id);
  return (
    <ListSection title="Runs on">
      <ListRow
        label="Model"
        icon={Cpu}
        description={[options.model.name, options.model.effort].filter(Boolean).join(" · ")}
        onPress={() =>
          navigation.navigate("Model", {
            server: connection.server,
            sessionId: props.bot.sessionId,
          })
        }
      />
      <ListRow
        label="Computer"
        icon={Monitor}
        description={options.computerText}
        onPress={() =>
          navigation.navigate("Computer", { server: connection.server, botId: props.bot.id })
        }
      />
    </ListSection>
  );
}

export function SecretsSection(props: { bot: Bot }) {
  const navigation = useNavigation<Navigation>();
  const connection = useConnection();
  const allowing = useAlwaysAllow(props.bot.id, true);
  return (
    <ListSection title="Secrets" footer={allowing.error || undefined}>
      <ListRow
        label="Always allow secrets"
        description={alwaysAllowDescription}
        value={allowing.alwaysAllow === true ? "On" : "Off"}
        onPress={() => navigation.navigate("ManageAlwaysAllow", { server: connection.server })}
      />
    </ListSection>
  );
}

function ThisPhoneSection() {
  const show = useBotActivityStore((state) => state.show);
  return (
    <ListSection title="This phone">
      <SwitchRow
        label="Show bot activity"
        description="A folded line under each reply with the tool calls and thinking behind it."
        on={show}
        onChange={(next) => void setShowBotActivity(next)}
      />
    </ListSection>
  );
}

function ManageSection(props: { bot: Bot; settings: Settings }) {
  const navigation = useNavigation<Navigation>();
  const { bot, settings } = props;
  function askDelete() {
    confirm({
      title: `Delete ${bot.name}?`,
      message: `${bot.name} stops working and leaves the sidebar. Its chat and memory stay on disk.`,
      confirmText: "Delete",
      destructive: true,
      onConfirm: () => void settings.remove(() => navigation.popToTop()),
    });
  }
  return (
    <ListSection>
      <ListRow
        label={bot.pinned ? "Unpin" : "Pin"}
        icon={Pin}
        trailing={null}
        onPress={() => void settings.update({ pinned: !bot.pinned })}
      />
      <ListRow
        label={bot.hidden ? "Show in the list" : "Hide from the list"}
        icon={EyeOff}
        trailing={null}
        onPress={() => void settings.update({ hidden: !bot.hidden })}
      />
      <ListRow
        label="Delete"
        icon={Trash2}
        tone="danger"
        trailing={null}
        onPress={settings.busy ? undefined : askDelete}
      />
    </ListSection>
  );
}

function SettingsBody(props: { botId: string }) {
  const settings = useBotSettings(props.botId);
  const bot = settings.bot;
  if (bot === undefined) return null;
  return (
    <ScrollView
      contentContainerClassName="gap-6 px-4 pt-6 pb-10"
      keyboardShouldPersistTaps="handled"
    >
      {settings.error ? (
        <View className="px-4">
          <ErrorLine message={settings.error} />
        </View>
      ) : null}
      {settings.owner ? <IdentitySection bot={bot} settings={settings} /> : null}
      {settings.owner ? <RunsOnSection bot={bot} /> : null}
      {settings.owner ? <SharingSection bot={bot} myId={settings.myId} /> : null}
      {settings.owner ? <SecretsSection bot={bot} /> : null}
      <ThisPhoneSection />
      {settings.owner ? <ManageSection bot={bot} settings={settings} /> : null}
    </ScrollView>
  );
}

export function BotSettingsScreen() {
  const navigation = useNavigation();
  const { params } = useRoute<RouteProp<Routes, "BotSettings">>();
  return (
    <ServerProvider server={params.server}>
      <ScreenFrame title="Settings" onBack={() => navigation.goBack()}>
        <SettingsBody botId={params.botId} />
      </ScreenFrame>
    </ServerProvider>
  );
}
