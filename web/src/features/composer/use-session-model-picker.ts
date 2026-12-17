import { describeError, setSessionSelection } from "~/api/client";
import type { Session } from "~/api/types";
import {
  type HarnessSelection,
  resolveSelection,
  withModel,
  withOption,
} from "~/features/composer/harness-selection";
import { rememberSelection } from "~/features/composer/last-selection";
import { useHarnessCatalogs } from "~/features/composer/use-harness-catalogs";
import { composerModelPicker } from "~/features/composer/use-provider-model-picker";
import { setSessionError, upsertSession } from "~/state/sessions-store";

function storedSelection(session: Session | null): HarnessSelection | null {
  if (session === null || session.harness === "") return null;
  return { harness: session.harness, model: session.model, modelOptions: session.modelOptions };
}

export function useSessionModelPicker(session: Session | null) {
  const catalogs = useHarnessCatalogs();
  const stored = storedSelection(session);
  const selection = catalogs.length > 0 ? resolveSelection(catalogs, stored) : stored;
  const answering = session?.running ?? false;
  const lockedHarnessId = answering ? (stored?.harness ?? selection?.harness ?? null) : null;

  async function save(next: HarnessSelection) {
    if (session === null) return;
    rememberSelection(localStorage, next);
    try {
      upsertSession(await setSessionSelection(session.id, next));
    } catch (error) {
      setSessionError(session.id, describeError(error, "Could not change the model."));
    }
  }

  return composerModelPicker({
    catalogs,
    selection,
    lockedHarnessId,
    changeModel: (harnessId, modelId) =>
      void save(withModel(catalogs, selection, harnessId, modelId)),
    changeOption: (optionId, choiceId) => {
      if (selection) void save(withOption(selection, optionId, choiceId));
    },
  });
}
