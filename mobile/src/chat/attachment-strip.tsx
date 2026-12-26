import { useNavigation } from "@react-navigation/native";
import type { NativeStackNavigationProp } from "@react-navigation/native-stack";
import { FileText, X } from "lucide-react-native";
import { Image, Pressable, ScrollView, View } from "react-native";

import { imagePreviewTarget } from "@/chat/attachment-preview";
import type { DraftAttachment } from "@/chat/use-composer";
import type { Routes } from "@/navigation/routes";
import { AppText } from "@/ui/app-text";
import { Spinner } from "@/ui/spinner";
import { useTokenColor } from "@/ui/use-token-color";
import { useConnection } from "@/workspaces/server-context";

const tileSize = 64;

type Navigation = NativeStackNavigationProp<Routes>;

function TilePreview(props: { attachment: DraftAttachment }) {
  const muted = useTokenColor("text-muted-foreground");
  if (props.attachment.mimeType.startsWith("image/")) {
    return (
      <Image
        source={{ uri: props.attachment.uri }}
        style={{ width: tileSize, height: tileSize }}
        resizeMode="cover"
      />
    );
  }
  return (
    <View className="flex-1 items-center justify-center gap-1 px-1.5">
      <FileText size={22} color={muted} />
      <AppText numberOfLines={2} className="text-center text-xs text-muted-foreground">
        {props.attachment.name}
      </AppText>
    </View>
  );
}

function Tile(props: { attachment: DraftAttachment; onRemove: () => void }) {
  const navigation = useNavigation<Navigation>();
  const connection = useConnection();
  const glyph = useTokenColor("bg-sheet");
  const uploading = props.attachment.id === null;
  const previewTarget = imagePreviewTarget(props.attachment);
  const preview = <TilePreview attachment={props.attachment} />;
  return (
    <View style={{ width: tileSize, height: tileSize }}>
      <View
        className="overflow-hidden rounded-xl border border-border bg-grouped-card"
        style={{ width: tileSize, height: tileSize }}
      >
        {previewTarget === null ? (
          preview
        ) : (
          <Pressable
            accessibilityRole="imagebutton"
            accessibilityLabel={`Preview ${props.attachment.name}`}
            onPress={() =>
              navigation.navigate("Page", { server: connection.server, ...previewTarget })
            }
          >
            {preview}
          </Pressable>
        )}
        {uploading ? (
          <View className="absolute inset-0 items-center justify-center bg-black/40">
            <Spinner colorClass="text-primary-foreground" />
          </View>
        ) : null}
      </View>
      <Pressable
        accessibilityRole="button"
        accessibilityLabel={`Remove ${props.attachment.name}`}
        onPress={props.onRemove}
        hitSlop={8}
        className="absolute -top-1.5 -right-1.5 size-6 items-center justify-center rounded-full border-2 border-sheet bg-foreground"
      >
        <X size={14} color={glyph} />
      </Pressable>
    </View>
  );
}

export function AttachmentStrip(props: {
  attachments: DraftAttachment[];
  onRemove: (key: string) => void;
}) {
  if (props.attachments.length === 0) return null;
  return (
    <ScrollView
      horizontal
      showsHorizontalScrollIndicator={false}
      keyboardShouldPersistTaps="handled"
      contentContainerClassName="gap-3 px-1 pt-2 pb-1"
    >
      {props.attachments.map((attachment) => (
        <Tile
          key={attachment.key}
          attachment={attachment}
          onRemove={() => props.onRemove(attachment.key)}
        />
      ))}
    </ScrollView>
  );
}
