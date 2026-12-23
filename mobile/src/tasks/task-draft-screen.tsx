import { type RouteProp, useNavigation, useRoute } from "@react-navigation/native";
import { ArrowUp } from "lucide-react-native";
import { TextInput, View } from "react-native";
import { KeyboardAvoidingView } from "react-native-keyboard-controller";
import { SafeAreaView } from "react-native-safe-area-context";

import type { Routes } from "@/navigation/routes";
import { useTaskDraft } from "@/tasks/use-task-draft";
import { AppText } from "@/ui/app-text";
import { ErrorLine } from "@/ui/error-line";
import { IconButton } from "@/ui/icon-button";
import { ScreenFrame } from "@/ui/screen-frame";
import { useTokenColor } from "@/ui/use-token-color";
import { ServerProvider } from "@/workspaces/server-context";

function DraftBody() {
  const { params } = useRoute<RouteProp<Routes, "TaskDraft">>();
  const draft = useTaskDraft(params.taskId, params.title);
  const placeholder = useTokenColor("text-muted-foreground");
  return (
    <SafeAreaView edges={["bottom"]} style={{ flex: 1 }}>
      <KeyboardAvoidingView behavior="padding" automaticOffset style={{ flex: 1 }}>
        <View className="flex-1 items-center justify-center gap-2 px-8">
          <AppText className="text-center text-sm text-muted-foreground">
            Send a message to start working on this task here.
          </AppText>
          <ErrorLine message={draft.error} />
        </View>
        <View className="px-3 pb-2">
          <View className="flex-row items-end gap-1 rounded-3xl border border-border bg-card py-1 pr-1 pl-4">
            <TextInput
              value={draft.text}
              onChangeText={draft.setText}
              placeholder="Write the first message"
              placeholderTextColor={placeholder}
              multiline
              autoFocus
              className="max-h-40 min-h-9 flex-1 py-2 font-sans text-chat text-foreground"
            />
            <IconButton
              icon={ArrowUp}
              label="Send"
              variant="primary"
              small
              disabled={draft.text.trim() === "" || draft.sending}
              onPress={() => void draft.send()}
            />
          </View>
        </View>
      </KeyboardAvoidingView>
    </SafeAreaView>
  );
}

export function TaskDraftScreen() {
  const navigation = useNavigation();
  const { params } = useRoute<RouteProp<Routes, "TaskDraft">>();
  return (
    <ServerProvider server={params.server}>
      <ScreenFrame title={params.title} onBack={() => navigation.goBack()}>
        <DraftBody />
      </ScreenFrame>
    </ServerProvider>
  );
}
