import { useNavigation } from "@react-navigation/native";
import type { NativeStackNavigationProp } from "@react-navigation/native-stack";

import type { Bot } from "~/api/types";

import type { Routes } from "@/navigation/routes";
import { ListRow } from "@/ui/list-row";
import { ListSection } from "@/ui/list-section";
import { useBotSharing } from "@/bot-settings/use-bot-sharing";
import { useConnection } from "@/workspaces/server-context";

type Navigation = NativeStackNavigationProp<Routes>;

export function accessSummary(sharedWith: string[], everyone: boolean): string {
  if (everyone) return "Everyone in this workspace has access.";
  if (sharedWith.length === 0) return "No additional people have access.";
  if (sharedWith.length === 1) return "1 person has access.";
  return `${sharedWith.length} people have access.`;
}

export function SharingSection(props: { bot: Bot; myId: string }) {
  const navigation = useNavigation<Navigation>();
  const connection = useConnection();
  const sharing = useBotSharing(props.bot, props.myId, true, false);
  if (!sharing.shown) return null;
  return (
    <ListSection
      title="Access"
      footer={sharing.unavailable ? "PC bots cannot be shared." : undefined}
    >
      {sharing.unavailable ? null : (
        <ListRow
          label="Manage access"
          description={accessSummary(sharing.sharedWith, sharing.everyone)}
          accessibilityLabel={`Manage access, ${accessSummary(sharing.sharedWith, sharing.everyone)}`}
          onPress={() =>
            navigation.navigate("ManageBotAccess", {
              server: connection.server,
              botId: props.bot.id,
            })
          }
        />
      )}
    </ListSection>
  );
}
