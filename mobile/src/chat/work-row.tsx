import { ChevronDown, ChevronRight } from "lucide-react-native";
import { useState } from "react";
import { Pressable, View } from "react-native";
import Animated, { FadeIn } from "react-native-reanimated";

import type { Item } from "~/api/types";
import type { WorkTimelineRow } from "~/features/chat/timeline-rows";
import { workEntryFailed, workEntryLabel } from "~/features/chat/tool-call-status";
import { workEntryIconName } from "~/features/chat/work-entry-icon-name";
import { summarizeWork } from "~/features/chat/work-summary";

import { workEntryDetail } from "@/chat/work-entry-detail";
import { WorkEntryDetails } from "@/chat/work-entry-details";
import { WorkEntryIcon } from "@/chat/work-entry-icon";
import { AppText } from "@/ui/app-text";
import { Spinner } from "@/ui/spinner";
import { useTokenColor } from "@/ui/use-token-color";

function Chevron(props: { open: boolean }) {
  const muted = useTokenColor("text-muted-foreground");
  const Icon = props.open ? ChevronDown : ChevronRight;
  return <Icon size={14} color={muted} />;
}

function WorkEntry(props: { entry: Item; active: boolean }) {
  const [open, setOpen] = useState(false);
  const failed = workEntryFailed(props.entry);
  const detail = workEntryDetail(props.entry);
  const label = workEntryLabel(props.entry, props.active);
  return (
    <View className="gap-1">
      <Pressable
        disabled={detail === null}
        onPress={() => setOpen((current) => !current)}
        accessibilityRole="button"
        accessibilityLabel={failed ? `${label}, failed` : label}
        accessibilityState={{ expanded: open }}
        className="min-h-8 flex-row items-center gap-2"
      >
        <WorkEntryIcon name={workEntryIconName(props.entry)} failed={failed} />
        <AppText numberOfLines={1} className="min-w-0 flex-1 text-sm text-muted-foreground">
          {failed ? `${label} · failed` : label}
        </AppText>
        {props.active ? <Spinner size={14} /> : null}
        {detail !== null ? <Chevron open={open} /> : null}
      </Pressable>
      {open && detail !== null ? <WorkEntryDetails detail={detail} /> : null}
    </View>
  );
}

function GroupHeader(props: { entries: Item[]; expanded: boolean; onToggle: () => void }) {
  const work = summarizeWork(props.entries);
  return (
    <Pressable
      onPress={props.onToggle}
      accessibilityRole="button"
      accessibilityLabel={work.summary}
      accessibilityState={{ expanded: props.expanded }}
      className="min-h-8 flex-row items-center gap-2"
    >
      <WorkEntryIcon name={work.iconName} failed={work.hasFailure} />
      <AppText numberOfLines={1} className="min-w-0 flex-1 text-sm text-muted-foreground">
        {work.summary}
      </AppText>
      <Chevron open={props.expanded} />
    </Pressable>
  );
}

function LiveHeader(props: { entry: Item; expanded: boolean; onToggle: () => void }) {
  const label = workEntryLabel(props.entry, true);
  return (
    <Pressable
      onPress={props.onToggle}
      accessibilityRole="button"
      accessibilityLabel={label}
      accessibilityState={{ expanded: props.expanded }}
      className="min-h-8 flex-row items-center gap-2"
    >
      <WorkEntryIcon name={workEntryIconName(props.entry)} />
      <AppText numberOfLines={1} className="min-w-0 flex-1 text-sm text-muted-foreground">
        {label}
      </AppText>
      <Spinner size={14} />
      <Chevron open={props.expanded} />
    </Pressable>
  );
}

function GroupEntries(props: { entries: Item[]; active: ReadonlySet<string> }) {
  return (
    <Animated.View entering={FadeIn.duration(140)}>
      <View className="ml-2 gap-0.5 border-l border-border pl-3">
        {props.entries.map((entry) => (
          <WorkEntry key={entry.id} entry={entry} active={props.active.has(entry.id)} />
        ))}
      </View>
    </Animated.View>
  );
}

export function WorkRow(props: { row: WorkTimelineRow; onToggle: () => void }) {
  const { row } = props;
  const active = new Set(row.activeEntryIds);
  const onlyEntry = row.entries.length === 1 ? row.entries[0] : undefined;
  if (onlyEntry !== undefined) {
    return (
      <View className="px-1">
        <WorkEntry entry={onlyEntry} active={active.has(onlyEntry.id)} />
      </View>
    );
  }
  const liveEntry = row.entries.findLast((entry) => active.has(entry.id));
  return (
    <View className="gap-0.5 px-1">
      {liveEntry ? (
        <LiveHeader entry={liveEntry} expanded={row.expanded} onToggle={props.onToggle} />
      ) : (
        <GroupHeader entries={row.entries} expanded={row.expanded} onToggle={props.onToggle} />
      )}
      {row.expanded ? <GroupEntries entries={row.entries} active={active} /> : null}
    </View>
  );
}
