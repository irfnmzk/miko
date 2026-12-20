import { useCallback, useState } from "react";

import { measureCoveredHeight, reservesSpaceSelector } from "~/features/chat/covered-height";

function noCleanup() {}

export function useElementHeight() {
  const [height, setHeight] = useState(0);
  const measureRef = useCallback((element: HTMLElement | null) => {
    if (element === null) return noCleanup;
    const measure = () => setHeight(measureCoveredHeight(element));
    const resizes = new ResizeObserver(measure);
    let watched: Element[] = [];
    const watchReservedSpace = () => {
      const reserved = Array.from(element.querySelectorAll(reservesSpaceSelector));
      if (sameElements(reserved, watched)) return;
      resizes.disconnect();
      resizes.observe(element);
      for (const child of reserved) resizes.observe(child);
      watched = reserved;
      measure();
    };
    const mutations = new MutationObserver(watchReservedSpace);
    mutations.observe(element, { childList: true, subtree: true });
    resizes.observe(element);
    watchReservedSpace();
    measure();
    return () => {
      mutations.disconnect();
      resizes.disconnect();
    };
  }, []);
  return { height, measureRef };
}

function sameElements(first: readonly Element[], second: readonly Element[]): boolean {
  return (
    first.length === second.length && first.every((element, index) => element === second[index])
  );
}
