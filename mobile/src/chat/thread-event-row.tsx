import { MessagesSquare } from "lucide-react-native";
import { Pressable, View } from "react-native";

import type { Item, ThreadMention } from "~/api/types";
import { ThreadEventRequest, ThreadEventStarted } from "~/api/types";
import { threadEventVerb } from "~/features/chat/thread-event-text";

import { useThreadLine } from "@/chat/use-thread-line";
import { AppText } from "@/ui/app-text";
import { cn } from "@/ui/cn";
import { useTokenColor } from "@/ui/use-token-color";

function LineIcon() {
  const color = useTokenColor("text-muted-foreground");
  return <MessagesSquare size={14} color={color} />;
}

function RequestLine(props: { text: string }) {
  return (
    <View className="max-w-[85%] flex-row items-start justify-center gap-1.5 self-center">
      <LineIcon />
      <AppText numberOfLines={2} className="shrink text-xs text-muted-foreground">
        From the main chat: {props.text}
      </AppText>
    </View>
  );
}

function TaskLine(props: { thread: ThreadMention }) {
  const line = useThreadLine(props.thread);
  return (
    <Pressable
      accessibilityRole="link"
      accessibilityLabel={[line.title, line.state].filter(Boolean).join(", ")}
      disabled={line.open === undefined}
      onPress={line.open}
      className="min-h-9 max-w-[85%] flex-row items-center gap-1.5 self-start pl-1 active:opacity-60"
    >
      <LineIcon />
      <AppText numberOfLines={1} className="shrink text-xs font-medium text-foreground">
        {line.title}
      </AppText>
      {line.state === null ? null : (
        <AppText className={cn("shrink-0 text-xs", line.stateClass)}>· {line.state}</AppText>
      )}
    </Pressable>
  );
}

function ChangeLine(props: { thread: ThreadMention }) {
  const line = useThreadLine(props.thread);
  return (
    <Pressable
      accessibilityRole="link"
      disabled={line.open === undefined}
      onPress={line.open}
      className="min-h-9 max-w-[85%] flex-row items-center justify-center gap-1.5 self-center active:opacity-60"
    >
      <LineIcon />
      <AppText numberOfLines={1} className="shrink text-xs text-muted-foreground">
        <AppText className="text-xs font-medium text-muted-foreground">{line.title}</AppText>{" "}
        {threadEventVerb(props.thread)}
      </AppText>
    </Pressable>
  );
}

export function ThreadEventRow(props: { item: Item; thread: ThreadMention }) {
  if (props.thread.event === ThreadEventRequest) return <RequestLine text={props.item.text} />;
  if (props.thread.event === ThreadEventStarted) return <TaskLine thread={props.thread} />;
  return <ChangeLine thread={props.thread} />;
}
