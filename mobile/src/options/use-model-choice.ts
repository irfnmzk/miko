import { useState } from "react";

import type { HarnessSelection } from "~/features/composer/harness-selection";
import { withModel, withOption } from "~/features/composer/harness-selection";
import {
  buildModelPickerItems,
  filterModelPickerItems,
} from "~/features/composer/model-picker-items";

import { describeError } from "@/api/connection";
import { setSessionSelection } from "@/api/endpoints";
import { upsertSession } from "@/live/live-store";
import { useLive } from "@/live/use-live";
import { currentSelection, lockedHarnessId, selectedModel } from "@/options/composer-options";
import { useConnection } from "@/workspaces/server-context";

export function useModelChoice(sessionId: string) {
  const connection = useConnection();
  const catalogs = useLive((live) => live.harnesses);
  const session = useLive((live) => live.sessions[sessionId]);
  const [error, setError] = useState("");
  const [query, setQuery] = useState("");
  const selection = currentSelection(catalogs, session);
  const locked = lockedHarnessId(session, selection);
  const [rail, setRail] = useState<string | null>(null);
  const shownHarnessId = rail ?? selection?.harness ?? catalogs[0]?.id ?? "";

  async function save(next: HarnessSelection) {
    setError("");
    try {
      upsertSession(connection.server, await setSessionSelection(connection, sessionId, next));
    } catch (failure) {
      setError(describeError(failure, "Couldn't change the model."));
    }
  }

  return {
    harnesses: catalogs.filter((catalog) => catalog.available),
    shownHarnessId,
    lockedHarnessId: locked,
    selection,
    model: selectedModel(catalogs, selection),
    items: filterModelPickerItems({
      items: buildModelPickerItems(catalogs),
      query,
      selectedHarnessId: shownHarnessId,
      lockedHarnessId: locked,
    }),
    searching: query.trim() !== "",
    query,
    setQuery,
    showHarness: setRail,
    error,
    chooseModel: (harnessId: string, modelId: string) =>
      void save(withModel(catalogs, selection, harnessId, modelId)),
    chooseOption: (optionId: string, choiceId: string) => {
      if (selection !== null) void save(withOption(selection, optionId, choiceId));
    },
  };
}
