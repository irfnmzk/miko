import { useNavigation } from "@react-navigation/native";
import type { NativeStackNavigationProp } from "@react-navigation/native-stack";
import { Paperclip } from "lucide-react-native";
import { Image, Pressable, View } from "react-native";

import type { Item } from "~/api/types";

import { type MessageFile, messageFilesOf } from "@/chat/message-files";
import type { Routes } from "@/navigation/routes";
import { useAuthHeaders } from "@/pages/use-auth-headers";
import { AppText } from "@/ui/app-text";
import { cn } from "@/ui/cn";
import { useTokenColor } from "@/ui/use-token-color";
import { useConnection } from "@/workspaces/server-context";

type Navigation = NativeStackNavigationProp<Routes>;

function ImageFile(props: { file: MessageFile }) {
  const navigation = useNavigation<Navigation>();
  const connection = useConnection();
  const headers = useAuthHeaders();
  return (
    <Pressable
      accessibilityRole="imagebutton"
      accessibilityLabel={`Open ${props.file.name}`}
      onPress={() =>
        navigation.navigate("Page", {
          server: connection.server,
          url: props.file.url,
          kind: "image",
          title: props.file.name,
        })
      }
      className="overflow-hidden rounded-2xl border border-border"
    >
      <Image
        source={{ uri: props.file.url, headers }}
        resizeMode="cover"
        style={{ width: 220, height: 220 }}
      />
    </Pressable>
  );
}

function OtherFile(props: { file: MessageFile }) {
  const muted = useTokenColor("text-muted-foreground");
  return (
    <View className="max-w-[80%] flex-row items-center gap-1.5 rounded-xl border border-border bg-card px-3 py-1.5">
      <Paperclip size={14} color={muted} />
      <AppText numberOfLines={1} className="shrink text-xs">
        {props.file.name}
      </AppText>
    </View>
  );
}

export function MessageFileList(props: { item: Item; align: "start" | "end" }) {
  const connection = useConnection();
  const files = messageFilesOf(connection, props.item);
  if (files.length === 0) return null;
  return (
    <View className={cn("gap-1", props.align === "end" ? "items-end" : "items-start")}>
      {files.map((file) =>
        file.image ? (
          <ImageFile key={file.key} file={file} />
        ) : (
          <OtherFile key={file.key} file={file} />
        ),
      )}
    </View>
  );
}
