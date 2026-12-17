import { AddedModelRow } from "~/features/harnesses/miko/added-model-row";
import { ModelSearch } from "~/features/harnesses/miko/model-search";
import { useModelBrowser } from "~/features/harnesses/miko/use-model-browser";
import { SettingsGroup, SettingsSection } from "~/features/settings/settings-section";

export function ModelsSection() {
  const browser = useModelBrowser();
  return (
    <>
      <SettingsSection title="Your models">
        {browser.added.length === 0 && !browser.loading ? (
          <p className="text-sm text-muted-foreground">
            No models yet. Add the ones your bots should use below.
          </p>
        ) : null}
        {browser.added.length > 0 ? (
          <SettingsGroup label="Your models">
            {browser.added.map((model) => (
              <AddedModelRow
                key={model.selectionId}
                model={model}
                busy={browser.busyId === model.selectionId}
                onToggleVision={() => browser.toggleVision(model)}
                onRemove={() => browser.remove(model)}
              />
            ))}
          </SettingsGroup>
        ) : null}
      </SettingsSection>
      <SettingsSection title="Add models">
        <ModelSearch browser={browser} />
      </SettingsSection>
    </>
  );
}
