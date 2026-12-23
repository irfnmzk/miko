import { ChevronDown, ChevronRight, CircleX, Wrench } from "lucide-react-native";
import { Pressable, View } from "react-native";

import type { Item } from "~/api/types";
import { workEntryFailed } from "~/features/chat/tool-call-status";
import type { WorkTimelineRow } from "~/features/chat/timeline-rows";
import { workEntryLabel } from "~/features/chat/tool-call-status";

import { AppText } from "@/ui/app-text";
import { useTokenColor } from "@/ui/use-token-color";
import { Spinner } from "@/ui/spinner";

function WorkEntry(props: { entry: Item; active: boolean }) {
  const muted = useTokenColor("text-muted-foreground");
  const failedColor = useTokenColor("text-error-foreground");
  const failed = workEntryFailed(props.entry);
  return (
    <View className="flex-row items-center gap-2 py-1">
      {failed ? <CircleX size={14} color={failedColor} /> : <Wrench size={14} color={muted} />}
      <AppText numberOfLines={1} className="min-w-0 flex-1 text-sm text-muted-foreground">
        {workEntryLabel(props.entry, props.active)}
        {failed ? " · failed" : ""}
      </AppText>
      {props.active ? <Spinner /> : null}
    </View>
  );
}

export function WorkRow(props: { row: WorkTimelineRow; onToggle: () => void }) {
  const muted = useTokenColor("text-muted-foreground");
  const active = new Set(props.row.activeEntryIds);
  const shown = props.row.expanded ? props.row.entries : props.row.entries.slice(-1);
  const hidden = props.row.entries.length - shown.length;
  const Chevron = props.row.expanded ? ChevronDown : ChevronRight;
  return (
    <View className="px-1">
      {props.row.entries.length > 1 ? (
        <Pressable
          onPress={props.onToggle}
          className="flex-row items-center gap-1 py-1"
          accessibilityRole="button"
        >
          <Chevron size={14} color={muted} />
          <AppText className="text-xs text-muted-foreground">
            {props.row.expanded ? "Hide steps" : `${hidden} more step${hidden === 1 ? "" : "s"}`}
          </AppText>
        </Pressable>
      ) : null}
      {shown.map((entry) => (
        <WorkEntry key={entry.id} entry={entry} active={active.has(entry.id)} />
      ))}
    </View>
  );
}
