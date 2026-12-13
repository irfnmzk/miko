import {
  type HarnessSelection,
  resolveSelection,
  withModel,
  withOption,
} from "~/features/composer/harness-selection";
import { readLastSelection, rememberSelection } from "~/features/composer/last-selection";
import { useHarnessCatalogs } from "~/features/composer/use-harness-catalogs";
import { composerModelPicker } from "~/features/composer/use-provider-model-picker";
import { type Draft, updateDraft } from "~/state/drafts-store";

export function useDraftModelPicker(draft: Draft) {
  const catalogs = useHarnessCatalogs();
  const preferred = draft.selection ?? readLastSelection(localStorage);
  const selection = catalogs.length > 0 ? resolveSelection(catalogs, preferred) : preferred;

  function save(next: HarnessSelection) {
    rememberSelection(localStorage, next);
    updateDraft(draft.id, { selection: next });
  }

  return {
    selection,
    picker: composerModelPicker({
      catalogs,
      selection,
      lockedHarnessId: null,
      changeModel: (harnessId, modelId) => save(withModel(catalogs, selection, harnessId, modelId)),
      changeOption: (optionId, choiceId) => {
        if (selection) save(withOption(selection, optionId, choiceId));
      },
    }),
  };
}
