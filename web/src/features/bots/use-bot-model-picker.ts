import { useState } from "react";

import {
  type HarnessSelection,
  resolveSelection,
  withModel,
  withOption,
} from "~/features/composer/harness-selection";
import { readLastSelection, rememberSelection } from "~/features/composer/last-selection";
import { useHarnessCatalogs } from "~/features/composer/use-harness-catalogs";
import { composerModelPicker } from "~/features/composer/use-provider-model-picker";

export function useBotModelPicker() {
  const catalogs = useHarnessCatalogs();
  const [chosen, setChosen] = useState<HarnessSelection | null>(() =>
    readLastSelection(localStorage),
  );
  const selection = catalogs.length > 0 ? resolveSelection(catalogs, chosen) : chosen;

  function save(next: HarnessSelection) {
    rememberSelection(localStorage, next);
    setChosen(next);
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
