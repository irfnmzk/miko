import { type RefObject, useEffect, useRef, useState } from "react";

import { pinEndpointModel } from "~/api/client";
import type { HarnessCatalog } from "~/api/types";
import {
  buildModelPickerItems,
  filterModelPickerItems,
  modelPickerKey,
  type ModelPickerItem,
  unstarredModelItems,
} from "~/features/composer/model-picker-items";
import { loadEndpointModels, useEndpointModelsStore } from "~/state/endpoint-models-store";
import { useIsOwner } from "~/state/me-store";

interface PickerInput {
  catalogs: readonly HarnessCatalog[];
  activeHarnessId: string;
  activeModelId: string;
  lockedHarnessId: string | null;
  searchInputRef: RefObject<HTMLInputElement | null>;
  onModelChange: (harnessId: string, modelId: string) => void;
}

async function starModel(selectionId: string) {
  const slash = selectionId.indexOf("/");
  if (slash < 0) return;
  await pinEndpointModel(selectionId.slice(0, slash), selectionId.slice(slash + 1), true);
}

export function useModelPickerContent(input: PickerInput) {
  const [query, setQuery] = useState("");
  const [selectedHarnessId, setSelectedHarnessId] = useState(
    input.lockedHarnessId ?? input.activeHarnessId,
  );
  const highlightedKeyRef = useRef<string | null>(null);
  const isOwner = useIsOwner();
  const endpointModels = useEndpointModelsStore((state) => state.models);
  useEffect(() => {
    if (isOwner) void loadEndpointModels();
  }, [isOwner]);
  const searchable = isOwner ? unstarredModelItems(endpointModels, input.catalogs) : [];
  const allItems = [...buildModelPickerItems(input.catalogs), ...searchable];
  const items = filterModelPickerItems({
    items: allItems,
    query,
    selectedHarnessId,
    lockedHarnessId: input.lockedHarnessId,
  });
  const itemByKey = new Map<string, ModelPickerItem>(allItems.map((item) => [item.key, item]));
  const activeKey = modelPickerKey(input.activeHarnessId, input.activeModelId);
  const searching = query.trim().length > 0;

  const focusSearch = () => input.searchInputRef.current?.focus({ preventScroll: true });

  const selectKey = (key: string): boolean => {
    const item = itemByKey.get(key);
    if (!item) return false;
    if (!item.starred) void starModel(item.modelId);
    input.onModelChange(item.harnessId, item.modelId);
    return true;
  };

  return {
    query,
    setQuery,
    selectedHarnessId,
    showSidebar: !searching && input.catalogs.length > 0,
    items,
    allKeys: allItems.map((item) => item.key),
    filteredKeys: items.map((item) => item.key),
    activeKey,
    highlightedKey: () => highlightedKeyRef.current,
    setHighlightedKey: (key: string | null) => {
      highlightedKeyRef.current = key;
    },
    focusSearch,
    selectKey,
    selectHarness: (harnessId: string) => {
      setSelectedHarnessId(harnessId);
      if (window.matchMedia("(pointer: coarse)").matches) return;
      window.requestAnimationFrame(focusSearch);
    },
    pickHighlightedIfNew: (): boolean => {
      const highlighted = highlightedKeyRef.current;
      if (highlighted === null || highlighted === activeKey) return false;
      return selectKey(highlighted);
    },
  };
}
