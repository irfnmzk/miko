import type { Bot } from "~/api/types";

import { useBotSharing } from "@/bot-settings/use-bot-sharing";
import { ErrorLine } from "@/ui/error-line";
import { ListSection } from "@/ui/list-section";
import { SwitchRow } from "@/ui/switch-row";
import { View } from "react-native";

export function SharingSection(props: { bot: Bot; myId: string }) {
  const sharing = useBotSharing(props.bot, props.myId, true);
  if (!sharing.shown && sharing.error === "") return null;
  const everyone = props.bot.sharedWithAll;
  const shared = new Set(props.bot.sharedWith ?? []);
  return (
    <ListSection
      title="Share with"
      footer={sharing.unavailable ? "PC bots cannot be shared." : undefined}
    >
      {sharing.error ? (
        <View className="px-4 pt-3">
          <ErrorLine message={sharing.error} />
        </View>
      ) : null}
      <SwitchRow
        label="Everyone in this workspace"
        on={everyone}
        disabled={sharing.unavailable}
        onChange={sharing.setEveryone}
      />
      {sharing.members.map((member) => (
        <SwitchRow
          key={member.id}
          label={member.name || "Someone"}
          on={everyone || shared.has(member.id)}
          disabled={sharing.unavailable || everyone}
          onChange={() => sharing.toggleMember(member.id)}
        />
      ))}
    </ListSection>
  );
}
