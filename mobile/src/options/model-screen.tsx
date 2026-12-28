import { LegendList } from "@legendapp/list/react-native";
import { useNavigation, type RouteProp, useRoute } from "@react-navigation/native";
import { Search } from "lucide-react-native";
import { TextInput, View } from "react-native";
import { useSafeAreaInsets } from "react-native-safe-area-context";

import type { ModelPickerItem } from "~/features/composer/model-picker-items";

import type { Routes } from "@/navigation/routes";
import { ModelOptionsCard } from "@/options/model-options-card";
import { ModelRail } from "@/options/model-rail";
import { ModelRow } from "@/options/model-row";
import { ProviderIcon } from "@/options/provider-icon";
import { useModelChoice } from "@/options/use-model-choice";
import { WorkspaceSettingsAction } from "@/settings/workspace-settings-action";
import { AppText } from "@/ui/app-text";
import { EmptyState } from "@/ui/empty-state";
import { ErrorLine } from "@/ui/error-line";
import { ScreenFrame } from "@/ui/screen-frame";
import { useTokenColor } from "@/ui/use-token-color";
import { ServerProvider } from "@/workspaces/server-context";

type Choice = ReturnType<typeof useModelChoice>;

function SearchField(props: { value: string; onChange: (value: string) => void }) {
  const muted = useTokenColor("text-muted-foreground");
  return (
    <View className="mx-4 mt-2 mb-1 h-11 flex-row items-center gap-2 rounded-xl bg-grouped-card px-3">
      <Search size={16} color={muted} />
      <TextInput
        value={props.value}
        onChangeText={props.onChange}
        placeholder="Find a model"
        placeholderTextColor={muted}
        accessibilityLabel="Find a model"
        autoCorrect={false}
        autoCapitalize="none"
        className="flex-1 font-sans text-base text-foreground"
      />
    </View>
  );
}

function HarnessHeading(props: { choice: Choice }) {
  const catalog = props.choice.harnesses.find((item) => item.id === props.choice.shownHarnessId);
  if (catalog === undefined || props.choice.searching) return null;
  return (
    <View accessibilityRole="header" className="flex-row items-center gap-1.5 px-3.5 pt-1 pb-1.5">
      <ProviderIcon harnessId={catalog.id} logo="" size={15} />
      <AppText numberOfLines={1} className="shrink text-xs font-semibold text-muted-foreground">
        {catalog.name}
      </AppText>
    </View>
  );
}

function isChosen(choice: Choice, item: ModelPickerItem): boolean {
  return choice.selection?.harness === item.harnessId && choice.selection.model === item.modelId;
}

function ModelList(props: { choice: Choice }) {
  const { choice } = props;
  return (
    <LegendList
      data={choice.items}
      keyExtractor={(item) => item.key}
      estimatedItemSize={56}
      recycleItems={false}
      keyboardShouldPersistTaps="handled"
      keyboardDismissMode="on-drag"
      contentContainerStyle={{ paddingTop: 6, paddingBottom: 16 }}
      ListHeaderComponent={<HarnessHeading choice={choice} />}
      ListEmptyComponent={
        <AppText className="p-4 text-base text-muted-foreground">
          {choice.searching ? "No matching models" : "No available models"}
        </AppText>
      }
      renderItem={({ item }) => (
        <ModelRow
          item={item}
          selected={isChosen(choice, item)}
          showHarness={choice.searching}
          onPress={() => choice.chooseModel(item.harnessId, item.modelId)}
        />
      )}
    />
  );
}

function ModelBody(props: { sessionId: string; server: string }) {
  const choice = useModelChoice(props.sessionId);
  const insets = useSafeAreaInsets();
  if (choice.harnesses.length === 0) {
    return (
      <EmptyState
        title="No models yet"
        detail="On desktop, open Settings > Harnesses to set up a coding agent."
        action={<WorkspaceSettingsAction server={props.server} />}
      />
    );
  }
  return (
    <View className="flex-1" style={{ paddingBottom: insets.bottom }}>
      <SearchField value={choice.query} onChange={choice.setQuery} />
      {choice.error ? (
        <View className="px-4 py-1">
          <ErrorLine message={choice.error} />
        </View>
      ) : null}
      <View className="flex-1 flex-row">
        <ModelRail
          harnesses={choice.harnesses}
          shownHarnessId={choice.shownHarnessId}
          lockedHarnessId={choice.lockedHarnessId}
          onShow={choice.showHarness}
        />
        <View className="my-2 w-px bg-border" />
        <View className="flex-1">
          <View className="flex-1">
            <ModelList choice={choice} />
          </View>
          {choice.model && !choice.searching ? (
            <ModelOptionsCard
              model={choice.model}
              selection={choice.selection}
              onChoose={choice.chooseOption}
            />
          ) : null}
        </View>
      </View>
    </View>
  );
}

export function ModelScreen() {
  const navigation = useNavigation();
  const { params } = useRoute<RouteProp<Routes, "Model">>();
  return (
    <ServerProvider server={params.server}>
      <ScreenFrame title="Model" onBack={() => navigation.goBack()}>
        <ModelBody sessionId={params.sessionId} server={params.server} />
      </ScreenFrame>
    </ServerProvider>
  );
}
