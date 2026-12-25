import { ChevronDown, ChevronRight } from "lucide-react-native";
import { Pressable, View } from "react-native";

import type { PlanEntry } from "~/api/types";
import { elapsedMs, formatWorkingDurationLabel, formatWorkingTimer } from "~/lib/durations";
import { useNow } from "~/lib/use-now";

import { AppText } from "@/ui/app-text";
import { Spinner } from "@/ui/spinner";
import { useTokenColor } from "@/ui/use-token-color";

export function NoticeRow(props: { text: string }) {
  return <AppText className="px-6 text-center text-xs text-muted-foreground">{props.text}</AppText>;
}

export function ErrorRow(props: { text: string }) {
  return (
    <View className="rounded-xl bg-error-surface px-3 py-2">
      <AppText className="text-sm text-error-foreground">{props.text}</AppText>
    </View>
  );
}

export function WorkingRow(props: { label: string }) {
  return (
    <View className="flex-row items-center gap-2 px-1">
      <Spinner />
      <AppText numberOfLines={1} className="text-sm text-muted-foreground">
        {props.label}
      </AppText>
    </View>
  );
}

export function TimeRow(props: { date: string }) {
  const day = new Date(props.date);
  const text = Number.isNaN(day.getTime())
    ? props.date
    : day.toLocaleDateString(undefined, { weekday: "long", month: "short", day: "numeric" });
  return <AppText className="py-1 text-center text-xs text-muted-foreground">{text}</AppText>;
}

export function WorkingForRow(props: { startedAt: string }) {
  const now = useNow(1_000);
  return (
    <WorkingRow label={`Working for ${formatWorkingTimer(elapsedMs(props.startedAt, now))}`} />
  );
}

export function FoldRow(props: { durationMs: number; expanded: boolean; onToggle: () => void }) {
  const muted = useTokenColor("text-muted-foreground");
  const Chevron = props.expanded ? ChevronDown : ChevronRight;
  const label = `Worked for ${formatWorkingDurationLabel(props.durationMs)}`;
  return (
    <Pressable
      onPress={props.onToggle}
      accessibilityRole="button"
      accessibilityLabel={label}
      accessibilityState={{ expanded: props.expanded }}
      className="min-h-8 flex-row items-center gap-1 px-1"
    >
      <AppText className="text-sm text-muted-foreground">{label}</AppText>
      <Chevron size={14} color={muted} />
    </Pressable>
  );
}

const planMarks: Record<string, string> = { completed: "✓", in_progress: "→" };

export function PlanRow(props: { plan: PlanEntry[] }) {
  return (
    <View className="gap-1 rounded-xl border border-border bg-card px-3 py-2">
      {props.plan.map((entry) => (
        <AppText key={`${entry.status}:${entry.content}`} className="text-sm">
          {planMarks[entry.status] ?? "·"} {entry.content}
        </AppText>
      ))}
    </View>
  );
}

export function TextBubbleRow(props: { text: string; label?: string }) {
  return (
    <View className="max-w-[92%] gap-0.5 self-start rounded-2xl border border-border bg-bot-message-surface px-3.5 py-2">
      {props.label ? (
        <AppText className="text-label text-muted-foreground">{props.label}</AppText>
      ) : null}
      <AppText selectable className="text-chat">
        {props.text}
      </AppText>
    </View>
  );
}
