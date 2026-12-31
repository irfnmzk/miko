import { LegendList } from "@legendapp/list/react-native";
import { useNavigation } from "@react-navigation/native";
import type { NativeStackNavigationProp } from "@react-navigation/native-stack";
import { Plus } from "lucide-react-native";
import { useEffect, useMemo } from "react";
import { View } from "react-native";
import { useSafeAreaInsets } from "react-native-safe-area-context";

import type { Bot } from "~/api/types";

import { botIsUnread } from "~/features/bots/bot-unread";

import {
  createBotAction,
  createBotTargets,
  type CreateBotAction as CreateBotActionState,
} from "@/bots/create-bot-targets";
import { gapOffset, type PlacedRow } from "@/bots/bot-drag-layout";
import { rememberBots, useBotSeenStore } from "@/bots/bot-seen-store";
import { BotDragPreview } from "@/bots/bot-drag-preview";
import { ownChatList } from "@/bots/bot-list-rows";
import { moveActions } from "@/bots/bot-order";
import { BotRow } from "@/bots/bot-row";
import { DraggableBotRow } from "@/bots/draggable-bot-row";
import { ShiftingRow } from "@/bots/shifting-row";
import { useBotDrag } from "@/bots/use-bot-drag";
import { useBotOrder } from "@/bots/use-bot-order";
import { floatingTabs, tabBarClearance } from "@/home/home-tabs";
import { useLiveStore } from "@/live/live-store";
import type { Routes } from "@/navigation/routes";
import { AppText } from "@/ui/app-text";
import { Button } from "@/ui/button";
import { EmptyState } from "@/ui/empty-state";
import { IconButton } from "@/ui/icon-button";
import { ErrorLine } from "@/ui/error-line";
import { useWorkspacesStore } from "@/workspaces/workspaces-store";

type Navigation = NativeStackNavigationProp<Routes, "Home">;

const createButtonSize = 48;

function WorkspaceHeader(props: { name: string; status: string }) {
  return (
    <View className="flex-row items-baseline gap-2 px-4 pt-5 pb-1">
      <AppText
        numberOfLines={1}
        className="shrink text-subheading font-medium text-muted-foreground"
      >
        {props.name}
      </AppText>
      {props.status ? (
        <AppText numberOfLines={1} className="shrink text-xs text-warning-foreground">
          {props.status}
        </AppText>
      ) : null}
    </View>
  );
}

function GroupHeading(props: { label: string }) {
  return (
    <AppText numberOfLines={1} className="px-4 pt-3 pb-1 text-label text-muted-foreground">
      {props.label}
    </AppText>
  );
}

function NoWorkspaces(props: { unpaired: boolean }) {
  const navigation = useNavigation<Navigation>();
  return (
    <View className="flex-1 justify-center">
      <EmptyState
        title={props.unpaired ? "No paired workspaces" : "No workspaces connected"}
        detail={
          props.unpaired
            ? "Pair a workspace again or remove it from Settings."
            : "Add a workspace to chat with its bots."
        }
        action={
          <Button
            label="Add workspace"
            icon={Plus}
            tone="primary"
            onPress={() => navigation.navigate("AddWorkspace")}
          />
        }
      />
    </View>
  );
}

function EmptyGroup() {
  return <AppText className="px-4 pb-3 text-label text-muted-foreground">Drag chats here</AppText>;
}

function CreateBotButton(props: { action: CreateBotActionState; bottom: number }) {
  const navigation = useNavigation<Navigation>();
  const label = props.action.enabled
    ? "Create bot"
    : `Create bot unavailable. ${props.action.message}`;
  return (
    <View
      pointerEvents="box-none"
      style={{ position: "absolute", right: floatingTabs.edge, bottom: props.bottom }}
    >
      <IconButton
        label={label}
        icon={Plus}
        variant="primary"
        size={createButtonSize}
        small={false}
        disabled={!props.action.enabled}
        onPress={() => {
          if (props.action.enabled) navigation.navigate("CreateBot");
        }}
      />
    </View>
  );
}

function CreateBotUnavailable(props: { message: string }) {
  if (props.message === "") return null;
  return (
    <View className="px-4 pt-3">
      <AppText accessibilityRole="alert" className="text-sm text-muted-foreground">
        {props.message}
      </AppText>
    </View>
  );
}

function BotList() {
  const navigation = useNavigation<Navigation>();
  const insets = useSafeAreaInsets();
  const workspaces = useWorkspacesStore((state) => state.workspaces);
  const connections = useWorkspacesStore((state) => state.connections);
  const byServer = useLiveStore((state) => state.byServer);
  const seenByServer = useBotSeenStore((state) => state.seenByServer);
  const buttonBottom =
    insets.bottom + floatingTabs.bottom + (floatingTabs.height - createButtonSize) / 2;
  const clearance = tabBarClearance(insets.bottom);
  const targets = useMemo(
    () => createBotTargets(workspaces, connections, byServer),
    [byServer, connections, workspaces],
  );
  const createAction = useMemo(() => createBotAction(targets), [targets]);
  const order = useBotOrder();
  const drag = useBotDrag({ coveredBottom: clearance, onDrop: order.moveTo });
  const lists = useMemo(
    () => new Map(Object.entries(byServer).map(([server, live]) => [server, ownChatList(live)])),
    [byServer],
  );

  useEffect(() => {
    for (const [server, live] of Object.entries(byServer)) void rememberBots(server, live.bots);
  }, [byServer]);

  function openChat(server: string, bot: Bot) {
    navigation.navigate("Chat", {
      server,
      sessionId: bot.sessionId,
      botId: bot.id,
      title: bot.name,
    });
  }

  function renderRow(placed: PlacedRow) {
    const { row } = placed;
    if (row.kind === "workspace") return <WorkspaceHeader name={row.name} status={row.status} />;
    if (row.kind === "heading") return <GroupHeading label={row.label} />;
    if (row.kind === "empty") return <EmptyGroup />;
    const { server, bot } = row;
    const recent = botIsUnread(bot, seenByServer[server] ?? {}, null);
    const list = lists.get(server);
    if (row.groupId === null || list === undefined) {
      return <BotRow bot={bot} recent={recent} onPress={() => openChat(server, bot)} />;
    }
    return (
      <DraggableBotRow
        bot={bot}
        recent={recent}
        moves={moveActions(list, bot.id)}
        onPress={() => openChat(server, bot)}
        onMoveAction={(move) => order.moveBy(server, bot.id, move)}
        {...drag.handlersOf(placed)}
      />
    );
  }

  return (
    <View className="flex-1">
      <CreateBotUnavailable message={createAction.enabled ? "" : createAction.message} />
      {order.error ? (
        <View className="px-4 pt-4">
          <ErrorLine message={order.error} />
        </View>
      ) : null}
      <View className="flex-1 overflow-hidden" onLayout={drag.onLayout}>
        <LegendList
          ref={drag.list}
          data={drag.rows}
          extraData={[drag.source, drag.insertion]}
          keyExtractor={({ row }) => row.key}
          getItemType={({ row }) => row.kind}
          getFixedItemSize={({ height }) => height}
          renderItem={({ item }) => (
            <ShiftingRow
              height={item.height}
              offset={gapOffset(item.offset, drag.source, drag.insertion)}
              dragging={drag.source !== null}
              lifted={item.row.key === drag.source?.row.key}
            >
              {renderRow(item)}
            </ShiftingRow>
          )}
          alwaysRender={drag.source ? { keys: [drag.source.row.key] } : undefined}
          scrollEnabled={drag.source === null}
          onScroll={drag.onScroll}
          scrollEventThrottle={16}
          recycleItems={false}
          contentContainerStyle={{ paddingBottom: clearance }}
          style={{ flex: 1 }}
        />
        {drag.source && drag.bot ? (
          <BotDragPreview bot={drag.bot} height={drag.source.height} top={drag.previewTop} />
        ) : null}
      </View>
      <CreateBotButton action={createAction} bottom={buttonBottom} />
    </View>
  );
}

export function BotsPane() {
  const workspaces = useWorkspacesStore((state) => state.workspaces);
  const connections = useWorkspacesStore((state) => state.connections);
  const paired = workspaces.some((workspace) => connections[workspace.server] !== undefined);
  return paired ? <BotList /> : <NoWorkspaces unpaired={workspaces.length > 0} />;
}
