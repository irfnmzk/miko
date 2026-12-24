import { View } from "react-native";

import type { HarnessModel } from "~/api/types";
import type { HarnessSelection } from "~/features/composer/harness-selection";
import { selectedChoice } from "~/features/composer/harness-selection";

import { AppText } from "@/ui/app-text";
import { ChoiceMenu } from "@/ui/choice-menu";

export function ModelOptionsCard(props: {
  model: HarnessModel;
  selection: HarnessSelection | null;
  onChoose: (optionId: string, choiceId: string) => void;
}) {
  const { model } = props;
  if (model.options.length === 0) return null;
  return (
    <View className="px-2.5 pt-2.5 pb-3">
      <View className="mb-1.5 flex-row items-center gap-1.5 pl-1.5">
        <AppText className="text-xs font-semibold text-muted-foreground">Options</AppText>
        <AppText numberOfLines={1} className="shrink text-xs text-muted-foreground">
          {`· ${model.name}`}
        </AppText>
      </View>
      <View className="overflow-hidden rounded-2xl bg-grouped-card">
        {model.options.map((option, index) => {
          const current = selectedChoice(option, props.selection);
          return (
            <ChoiceMenu
              key={option.id}
              label={option.label}
              value={current?.label ?? ""}
              isLast={index === model.options.length - 1}
              choices={option.choices.map((choice) => ({
                id: choice.id,
                label: choice.label,
                selected: choice.id === current?.id,
              }))}
              onChoose={(choiceId) => props.onChoose(option.id, choiceId)}
            />
          );
        })}
      </View>
    </View>
  );
}
