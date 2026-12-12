import { useCallback, useState } from "react";

function noCleanup() {}

export function useElementHeight() {
  const [height, setHeight] = useState(0);
  const measureRef = useCallback((element: HTMLElement | null) => {
    if (element === null) return noCleanup;
    const observer = new ResizeObserver(() => setHeight(element.offsetHeight));
    observer.observe(element);
    setHeight(element.offsetHeight);
    return () => observer.disconnect();
  }, []);
  return { height, measureRef };
}
