import { Pressable, ScrollView, View } from "react-native";

import type { HarnessCatalog } from "~/api/types";

import { ProviderIcon } from "@/options/provider-icon";
import { cn } from "@/ui/cn";

export function ModelRail(props: {
  harnesses: HarnessCatalog[];
  shownHarnessId: string;
  lockedHarnessId: string | null;
  onShow: (harnessId: string) => void;
}) {
  return (
    <View className="w-14 items-center">
      <ScrollView
        className="w-full flex-1"
        contentContainerClassName="items-center gap-1 pt-2 pb-3"
        showsVerticalScrollIndicator={false}
      >
        {props.harnesses.map((catalog) => {
          const selected = catalog.id === props.shownHarnessId;
          const locked = props.lockedHarnessId !== null && props.lockedHarnessId !== catalog.id;
          return (
            <Pressable
              key={catalog.id}
              accessibilityRole="tab"
              accessibilityLabel={catalog.name}
              accessibilityState={{ selected, disabled: locked }}
              disabled={locked}
              onPress={() => props.onShow(catalog.id)}
              className={cn(
                "size-12 items-center justify-center rounded-xl active:opacity-60",
                selected && "bg-grouped-card",
              )}
              style={{ opacity: locked ? 0.4 : selected ? 1 : 0.72 }}
            >
              <ProviderIcon harnessId={catalog.id} logo="" size={24} />
            </Pressable>
          );
        })}
      </ScrollView>
    </View>
  );
}
