import { ChevronDown, ChevronUp, SquareTerminal } from "lucide-react-native";
import { Pressable, ScrollView, View } from "react-native";

import type { BackgroundCommand } from "~/api/types";
import {
  backgroundCountText,
  commandRunningText,
  commandTitle,
  longestRunningText,
} from "~/features/background/background-summary";
import { useNow } from "~/lib/use-now";

import { useBackgroundCommands } from "@/chat/use-background-commands";
import { AppText } from "@/ui/app-text";
import { ErrorLine } from "@/ui/error-line";
import { Spinner } from "@/ui/spinner";
import { useTokenColor } from "@/ui/use-token-color";

function CommandRow(props: {
  command: BackgroundCommand;
  now: number;
  stopping: boolean;
  onStop: () => void;
}) {
  return (
    <View className="min-h-11 flex-row items-center gap-2 px-2">
      <Spinner size={14} />
      <AppText numberOfLines={1} className="min-w-0 flex-1 font-mono text-xs text-foreground">
        {commandTitle(props.command)}
      </AppText>
      <AppText className="shrink-0 text-xs text-muted-foreground">
        {commandRunningText(props.command, props.now)}
      </AppText>
      <Pressable
        accessibilityRole="button"
        accessibilityLabel={`Stop ${commandTitle(props.command)}`}
        disabled={props.stopping}
        onPress={props.onStop}
        hitSlop={6}
        className="shrink-0 rounded-lg px-3 py-1.5 active:bg-accent"
        style={{ opacity: props.stopping ? 0.64 : 1 }}
      >
        <AppText className="text-xs font-medium text-foreground">
          {props.stopping ? "Stopping…" : "Stop"}
        </AppText>
      </Pressable>
    </View>
  );
}

export function BackgroundDrawer(props: { sessionId: string }) {
  const drawer = useBackgroundCommands(props.sessionId);
  const now = useNow(1_000);
  const muted = useTokenColor("text-muted-foreground");
  if (drawer.commands.length === 0) return null;
  const Chevron = drawer.open ? ChevronUp : ChevronDown;
  return (
    <View className="overflow-hidden rounded-2xl bg-card">
      <Pressable
        accessibilityRole="button"
        accessibilityState={{ expanded: drawer.open }}
        onPress={drawer.toggle}
        className="min-h-11 flex-row items-center gap-2 px-4 active:opacity-70"
      >
        <SquareTerminal size={14} color={muted} />
        <AppText className="text-xs font-medium text-foreground">
          {backgroundCountText(drawer.commands)}
        </AppText>
        <AppText className="text-xs text-muted-foreground">
          {longestRunningText(drawer.commands, now)}
        </AppText>
        <View className="grow" />
        <Chevron size={14} color={muted} />
      </Pressable>
      {drawer.open ? (
        <ScrollView style={{ maxHeight: 192 }} contentContainerClassName="px-2 pb-1">
          {drawer.commands.map((command) => (
            <CommandRow
              key={command.id}
              command={command}
              now={now}
              stopping={drawer.stopping.has(command.id)}
              onStop={() => drawer.stop(command.id)}
            />
          ))}
        </ScrollView>
      ) : null}
      {drawer.error ? (
        <View className="px-4 pb-2">
          <ErrorLine message={drawer.error} />
        </View>
      ) : null}
    </View>
  );
}
