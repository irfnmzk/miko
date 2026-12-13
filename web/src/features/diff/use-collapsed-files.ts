import { useCallback, useState } from "react";

import {
  toggledAllFiles,
  toggledFileKeys,
  withFileCollapsed,
} from "~/features/diff/diff-file-collapse";

interface ScopedCollapse {
  scopeKey: string;
  fileKeys: ReadonlySet<string>;
}

type CollapseChange = (current: ReadonlySet<string>) => ReadonlySet<string>;

const noFiles: ReadonlySet<string> = new Set();

export function useCollapsedFiles(scopeKey: string) {
  const [state, setState] = useState<ScopedCollapse>({ scopeKey, fileKeys: noFiles });
  const collapsed = state.scopeKey === scopeKey ? state.fileKeys : noFiles;

  const update = useCallback(
    (change: CollapseChange) => {
      setState((previous) => {
        const current = previous.scopeKey === scopeKey ? previous.fileKeys : noFiles;
        return { scopeKey, fileKeys: change(current) };
      });
    },
    [scopeKey],
  );

  const toggle = useCallback(
    (fileKey: string) => update((current) => toggledFileKeys(current, fileKey)),
    [update],
  );
  const setCollapsed = useCallback(
    (fileKey: string, value: boolean) =>
      update((current) => withFileCollapsed(current, fileKey, value)),
    [update],
  );
  const expand = useCallback(
    (fileKey: string) => update((current) => withFileCollapsed(current, fileKey, false)),
    [update],
  );
  const toggleAll = useCallback(
    (fileKeys: readonly string[]) => update((current) => toggledAllFiles(fileKeys, current)),
    [update],
  );

  return { collapsed, toggle, setCollapsed, expand, toggleAll };
}
