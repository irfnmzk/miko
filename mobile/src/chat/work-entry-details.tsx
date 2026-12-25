import { useState } from "react";
import { Pressable, View } from "react-native";
import Animated, { FadeIn } from "react-native-reanimated";

import { foldedLineLimit, isLongDetail, type WorkEntryDetail } from "@/chat/work-entry-detail";
import { AppText } from "@/ui/app-text";

function Block(props: { text: string; mono?: boolean }) {
  const [open, setOpen] = useState(false);
  const long = isLongDetail(props.text);
  return (
    <View className="gap-1">
      <AppText
        selectable
        numberOfLines={long && !open ? foldedLineLimit : undefined}
        className={
          props.mono
            ? "font-mono text-xs text-foreground"
            : "text-sm leading-relaxed text-muted-foreground"
        }
      >
        {props.text}
      </AppText>
      {long ? (
        <Pressable
          onPress={() => setOpen((current) => !current)}
          accessibilityRole="button"
          className="min-h-8 justify-center self-start"
        >
          <AppText className="text-xs font-medium text-primary">
            {open ? "Show less" : "Show more"}
          </AppText>
        </Pressable>
      ) : null}
    </View>
  );
}

export function WorkEntryDetails(props: { detail: WorkEntryDetail }) {
  const { detail } = props;
  return (
    <Animated.View entering={FadeIn.duration(140)}>
      <View className="ml-6 gap-2 rounded-xl border border-border bg-card px-3 py-2">
        {detail.thought ? <Block text={detail.thought} /> : null}
        {detail.command ? <Block mono text={`$ ${detail.command}`} /> : null}
        {detail.paths.map((path) => (
          <AppText
            key={path}
            selectable
            numberOfLines={1}
            className="font-mono text-xs text-foreground"
          >
            {path}
          </AppText>
        ))}
        {detail.input ? <Block mono text={detail.input} /> : null}
        {detail.hiddenOutputLines > 0 ? (
          <AppText className="text-xs text-muted-foreground">
            {`${detail.hiddenOutputLines} earlier lines not shown`}
          </AppText>
        ) : null}
        {detail.output ? <Block mono text={detail.output} /> : null}
      </View>
    </Animated.View>
  );
}
