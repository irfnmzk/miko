import { View } from "react-native";

import type { Item } from "~/api/types";

import { MessageFileList } from "@/chat/message-file-list";
import { AppText } from "@/ui/app-text";

export function UserRow(props: { item: Item }) {
  return (
    <View className="items-end gap-1">
      <MessageFileList item={props.item} align="end" />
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
