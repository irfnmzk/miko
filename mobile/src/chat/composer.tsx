import { ArrowUp, Camera, Folder, Image as ImageIcon, Plus, Square } from "lucide-react-native";
import { TextInput, View } from "react-native";

import { AttachmentStrip } from "@/chat/attachment-strip";
import { BackgroundDrawer } from "@/chat/background-drawer";
import { composerButton } from "@/chat/composer-button";
import { useComposer } from "@/chat/use-composer";
import { ComposerOptionsRow } from "@/options/composer-options-row";
import { ErrorLine } from "@/ui/error-line";
import { IconButton } from "@/ui/icon-button";
import { MenuButton } from "@/ui/menu-button";
import type { MenuAction } from "@/ui/menu-button-props";
import { useTokenColor } from "@/ui/use-token-color";

const attachActions: MenuAction[] = [
  { id: "camera", title: "Take photo", icon: Camera },
  { id: "photos", title: "Photo library", icon: ImageIcon },
  { id: "files", title: "Choose file", icon: Folder },
];

export function Composer(props: { sessionId: string; botId: string; running: boolean }) {
  const composer = useComposer(props.sessionId);
  const placeholder = useTokenColor("text-muted-foreground");
  const empty = composer.text.trim() === "" && composer.attachments.length === 0;
  const button = composerButton(props.running, empty);
  return (
    <View className="gap-2 border-t border-border bg-background px-3 pb-2 pt-2">
      <BackgroundDrawer sessionId={props.sessionId} />
      <ComposerOptionsRow sessionId={props.sessionId} botId={props.botId} />
      <AttachmentStrip attachments={composer.attachments} onRemove={composer.remove} />
      <View className="flex-row items-end gap-1 rounded-3xl border border-border bg-card py-1 pl-1 pr-1">
        <MenuButton
          icon={Plus}
          label="Add attachment"
          actions={attachActions}
          onSelect={(id) => {
            if (id === "camera") composer.takePhoto();
            else if (id === "photos") composer.attachPhoto();
            else composer.attachFile();
          }}
        />
        <TextInput
          value={composer.text}
          onChangeText={composer.setText}
          placeholder={composer.uploading ? "Uploading…" : "Message"}
          placeholderTextColor={placeholder}
          multiline
          className="max-h-40 min-h-9 flex-1 py-2 font-sans text-chat text-foreground"
        />
        {button.stop ? (
          <IconButton
            icon={Square}
            label="Stop"
            small
            variant={button.variant}
            onPress={composer.stop}
          />
        ) : (
          <IconButton
            icon={ArrowUp}
            label="Send"
            small
            variant={button.variant}
            disabled={empty || composer.sending || composer.uploading}
            onPress={composer.send}
          />
        )}
      </View>
      <ErrorLine message={composer.error} />
    </View>
  );
}
