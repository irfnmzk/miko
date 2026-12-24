import { LegendList } from "@legendapp/list/react-native";
import { useNavigation } from "@react-navigation/native";
import type { NativeStackNavigationProp } from "@react-navigation/native-stack";
import { Plus } from "lucide-react-native";
import { useMemo } from "react";
import { View } from "react-native";
import { useSafeAreaInsets } from "react-native-safe-area-context";

import { type BotListRow, botListRows } from "@/bots/bot-list-rows";
import { BotRow } from "@/bots/bot-row";
import { tabBarClearance } from "@/home/home-tabs";
import { useLiveStore } from "@/live/live-store";
import type { Routes } from "@/navigation/routes";
import { AppText } from "@/ui/app-text";
import { Button } from "@/ui/button";
import { EmptyState } from "@/ui/empty-state";
import { useWorkspacesStore } from "@/workspaces/workspaces-store";

type Navigation = NativeStackNavigationProp<Routes, "Home">;

function WorkspaceHeader(props: { name: string; status: string }) {
  return (
    <View className="flex-row items-baseline gap-2 px-4 pt-5 pb-1">
      <AppText numberOfLines={1} className="shrink text-sm font-medium text-muted-foreground">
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
    <AppText numberOfLines={1} className="px-4 pt-3 pb-1 text-xs text-muted-foreground">
      {props.label}
    </AppText>
  );
}

function NoWorkspaces() {
  const navigation = useNavigation<Navigation>();
  return (
    <View className="flex-1 justify-center">
      <EmptyState
        title="No workspaces connected"
        detail="Add a workspace to chat with its bots."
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

export function BotsPane() {
  const navigation = useNavigation<Navigation>();
  const insets = useSafeAreaInsets();
  const workspaces = useWorkspacesStore((state) => state.workspaces);
  const byServer = useLiveStore((state) => state.byServer);
  const rows = useMemo(() => botListRows(workspaces, byServer), [workspaces, byServer]);

  if (workspaces.length === 0) return <NoWorkspaces />;

  function renderRow(row: BotListRow) {
    if (row.kind === "workspace") return <WorkspaceHeader name={row.name} status={row.status} />;
    if (row.kind === "heading") return <GroupHeading label={row.label} />;
    const { server, bot } = row;
    return (
      <BotRow
        bot={bot}
        onPress={() =>
          navigation.navigate("Chat", {
            server,
            sessionId: bot.sessionId,
            botId: bot.id,
            title: bot.name,
          })
        }
      />
    );
  }

  return (
    <LegendList
      data={rows}
      keyExtractor={(row) => row.key}
      getItemType={(row) => row.kind}
      renderItem={({ item }) => renderRow(item)}
      estimatedItemSize={64}
      recycleItems={false}
      contentContainerStyle={{ paddingBottom: tabBarClearance(insets.bottom) }}
      style={{ flex: 1 }}
    />
  );
}
