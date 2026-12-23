import { Paperclip } from "lucide-react-native";
import { View } from "react-native";

import type { Item } from "~/api/types";

import { AppText } from "@/ui/app-text";
import { useTokenColor } from "@/ui/use-token-color";

export function UserRow(props: { item: Item }) {
  const muted = useTokenColor("text-muted-foreground");
  const attachments = props.item.attachments ?? [];
  return (
    <View className="items-end gap-1">
      {attachments.map((attachment) => (
        <View
          key={attachment.id}
          className="max-w-[80%] flex-row items-center gap-1.5 rounded-xl border border-border bg-card px-3 py-1.5"
        >
          <Paperclip size={14} color={muted} />
          <AppText numberOfLines={1} className="shrink text-xs">
            {attachment.name}
          </AppText>
        </View>
      ))}
      {props.item.text.trim() ? (
        <View className="max-w-[80%] rounded-2xl bg-message-surface px-3.5 py-2">
          <AppText selectable className="text-chat">
            {props.item.text}
          </AppText>
        </View>
      ) : null}
      {props.item.steered ? (
        <AppText className="text-xs text-muted-foreground">Steered</AppText>
      ) : null}
    </View>
  );
}
