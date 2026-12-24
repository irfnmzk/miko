import { Clock, Ellipsis, Eye, Pause, Play, Trash2 } from "lucide-react-native";
import type { ReactNode } from "react";
import { View } from "react-native";

import type { Routine, Watcher } from "~/api/types";
import { watcherNote, watcherNoteIsWarning } from "~/features/watchers/watcher-status";

import type { useBotRoutines } from "@/bot/use-bot-routines";
import { AppText } from "@/ui/app-text";
import { cn } from "@/ui/cn";
import { IconButton } from "@/ui/icon-button";
import { MenuButton } from "@/ui/menu-button";
import { useTokenColor } from "@/ui/use-token-color";

type Actions = ReturnType<typeof useBotRoutines>;

function RoutineLine(props: {
  icon: typeof Clock;
  name: string;
  detail: string;
  paused: boolean;
  note: string | null;
  warning: boolean;
  onToggle: () => void;
  menu: ReactNode;
}) {
  const muted = useTokenColor("text-muted-foreground");
  const Icon = props.icon;
  return (
    <View className="gap-0.5 px-4 py-2">
      <View className="min-h-11 flex-row items-center gap-3">
        <View
          className={cn("min-w-0 flex-1 flex-row items-center gap-3", props.paused && "opacity-50")}
        >
          <Icon size={18} color={muted} />
          <View className="min-w-0 flex-1">
            <AppText numberOfLines={1} className="text-base">
              {props.name}
            </AppText>
            <AppText numberOfLines={1} className="text-xs text-muted-foreground">
              {props.paused ? `Paused · ${props.detail}` : props.detail}
            </AppText>
          </View>
        </View>
        <IconButton
          icon={props.paused ? Play : Pause}
          label={props.paused ? `Resume ${props.name}` : `Pause ${props.name}`}
          small
          onPress={props.onToggle}
        />
        {props.menu}
      </View>
      {props.note ? (
        <AppText
          numberOfLines={2}
          className={cn(
            "pl-8 text-xs",
            props.warning ? "text-warning-foreground" : "text-muted-foreground",
          )}
        >
          {props.note}
        </AppText>
      ) : null}
    </View>
  );
}

export function RoutineRow(props: { routine: Routine; actions: Actions }) {
  const { routine, actions } = props;
  return (
    <RoutineLine
      icon={Clock}
      name={routine.name}
      detail={routine.schedule}
      paused={routine.paused}
      note={null}
      warning={false}
      onToggle={() => actions.toggleRoutine(routine)}
      menu={
        <MenuButton
          icon={Ellipsis}
          label={`More actions for ${routine.name}`}
          actions={[
            { id: "run", title: "Run now", icon: Play },
            { id: "delete", title: "Delete", icon: Trash2 },
          ]}
          onSelect={(id) =>
            id === "run" ? actions.runRoutine(routine) : actions.deleteRoutine(routine)
          }
        />
      }
    />
  );
}

export function WatcherRow(props: { watcher: Watcher; actions: Actions }) {
  const { watcher, actions } = props;
  return (
    <RoutineLine
      icon={Eye}
      name={watcher.name}
      detail="Watching"
      paused={watcher.paused}
      note={watcherNote(watcher)}
      warning={watcherNoteIsWarning(watcher)}
      onToggle={() => actions.toggleWatcher(watcher)}
      menu={
        <MenuButton
          icon={Ellipsis}
          label={`More actions for ${watcher.name}`}
          actions={[{ id: "delete", title: "Delete", icon: Trash2 }]}
          onSelect={() => actions.deleteWatcher(watcher)}
        />
      }
    />
  );
}
