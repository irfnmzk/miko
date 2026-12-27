import { LegendList } from "@legendapp/list/react-native";
import { useFocusEffect, useNavigation, type RouteProp, useRoute } from "@react-navigation/native";
import type { NativeStackNavigationProp } from "@react-navigation/native-stack";
import { useCallback } from "react";
import { Info, ListChecks, Monitor } from "lucide-react-native";
import { View } from "react-native";
import { KeyboardAvoidingView } from "react-native-keyboard-controller";
import { SafeAreaView } from "react-native-safe-area-context";

import { markBotSeen } from "@/bots/bot-seen-store";
import { Composer } from "@/chat/composer";
import { RowView } from "@/chat/row-view";
import { useChat } from "@/chat/use-chat";
import { useLive } from "@/live/use-live";
import { TaskCompletionBar } from "@/tasks/task-completion-bar";
import { useBotTasksLoaded } from "@/tasks/use-bot-tasks";
import type { Routes } from "@/navigation/routes";
import { Button } from "@/ui/button";
import { EmptyState } from "@/ui/empty-state";
import { ErrorLine } from "@/ui/error-line";
import { IconButton } from "@/ui/icon-button";
import { ScreenFrame } from "@/ui/screen-frame";
import { ServerProvider } from "@/workspaces/server-context";
import { Spinner } from "@/ui/spinner";

type Navigation = NativeStackNavigationProp<Routes, "Chat">;

function BotButtons() {
  const navigation = useNavigation<Navigation>();
  const { params } = useRoute<RouteProp<Routes, "Chat">>();
  const target = { server: params.server, botId: params.botId, name: params.title };
  return (
    <View className="flex-row">
      <IconButton
        icon={ListChecks}
        label="Tasks"
        variant="header"
        onPress={() => navigation.navigate("Tasks", target)}
      />
      <IconButton
        icon={Monitor}
        label="Screen"
        variant="header"
        onPress={() => navigation.navigate("Screen", target)}
      />
      <IconButton
        icon={Info}
        label="Bot"
        variant="header"
        onPress={() => navigation.navigate("Bot", target)}
      />
    </View>
  );
}

export function ChatScreen() {
  const navigation = useNavigation<Navigation>();
  const { params } = useRoute<RouteProp<Routes, "Chat">>();
  return (
    <ServerProvider server={params.server}>
      <ScreenFrame
        title={params.title}
        onBack={() => navigation.goBack()}
        actions={params.taskId === undefined ? <BotButtons /> : undefined}
      >
        <ChatBody />
      </ScreenFrame>
    </ServerProvider>
  );
}

function ChatBody() {
  const { params } = useRoute<RouteProp<Routes, "Chat">>();
  const bot = useLive((live) => live.bots.find((known) => known.id === params.botId));
  const task = useLive((live) =>
    params.taskId === undefined
      ? undefined
      : (live.tasksByBot[params.botId] ?? []).find((known) => known.id === params.taskId),
  );
  const chat = useChat(params.sessionId);
  useBotTasksLoaded(params.botId);

  useFocusEffect(
    useCallback(() => {
      if (params.taskId === undefined && bot !== undefined) {
        void markBotSeen(params.server, bot);
      }
      return () => {
        if (params.taskId === undefined && bot !== undefined) {
          void markBotSeen(params.server, bot);
        }
      };
    }, [bot, params.server, params.taskId]),
  );

  return (
    <SafeAreaView edges={["bottom"]} style={{ flex: 1 }}>
      <KeyboardAvoidingView behavior="padding" automaticOffset style={{ flex: 1 }}>
        {chat.error ? (
          <View className="gap-2 px-4 py-2">
            <ErrorLine message={chat.error} />
            {chat.historyLoadFailed ? (
              <Button compact label="Retry" onPress={chat.retryOlder} />
            ) : null}
          </View>
        ) : null}
        {chat.loaded ? (
          <LegendList
            data={chat.rows}
            keyExtractor={(row) => row.id}
            getItemType={(row) => row.main.kind}
            renderItem={({ item }) => (
              <View className="px-3 py-1.5">
                <RowView row={item} botName={params.title} onToggle={chat.toggle} />
              </View>
            )}
            estimatedItemSize={80}
            recycleItems={false}
            alignItemsAtEnd
            initialScrollAtEnd
            maintainScrollAtEnd={{
              on: { dataAppend: true, layout: true, footerLayout: true, itemLayout: chat.running },
            }}
            maintainVisibleContentPosition
            onStartReached={chat.loadOlder}
            onEndReached={chat.loadNewer}
            onStartReachedThreshold={0.2}
            keyboardShouldPersistTaps="handled"
            ListEmptyComponent={
              chat.loadingHistory ? (
                <View className="items-center py-8">
                  <Spinner />
                </View>
              ) : (
                <EmptyState title="Say hello" detail="Messages you send here go to this bot." />
              )
            }
            contentContainerStyle={{ paddingTop: 8, paddingBottom: 16 }}
            style={{ flex: 1 }}
          />
        ) : (
          <View className="flex-1 items-center justify-center">
            <Spinner />
          </View>
        )}
        <TaskCompletionBar server={params.server} task={task} />
        <Composer sessionId={params.sessionId} botId={params.botId} running={chat.running} />
      </KeyboardAvoidingView>
    </SafeAreaView>
  );
}
