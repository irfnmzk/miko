import { useEffect, useRef } from "react";

import type { Item } from "~/api/types";
import { completedToolCallsTouchingFile } from "~/features/files/tool-call-file-touches";

export function useLiveFileReload(
  items: readonly Item[],
  sessionFolder: string,
  path: string | null,
  reloadIfUnchanged: () => void,
) {
  const touchesKey =
    path === null ? "" : completedToolCallsTouchingFile(items, sessionFolder, path);
  const handled = useRef({ path, touchesKey });

  useEffect(() => {
    const previous = handled.current;
    handled.current = { path, touchesKey };
    if (previous.path !== path || previous.touchesKey === touchesKey) return;
    reloadIfUnchanged();
  }, [path, touchesKey, reloadIfUnchanged]);
}
