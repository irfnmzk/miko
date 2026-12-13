import { useLayoutEffect, useRef, useState } from "react";

export function useFitsInline() {
  const containerRef = useRef<HTMLDivElement>(null);
  const inlineRef = useRef<HTMLSpanElement>(null);
  const [fitsInline, setFitsInline] = useState(false);

  useLayoutEffect(() => {
    const container = containerRef.current;
    const inline = inlineRef.current;
    if (!container || !inline) return undefined;
    const update = () =>
      setFitsInline(
        inline.getBoundingClientRect().width <= container.getBoundingClientRect().width,
      );
    update();
    const observer = new ResizeObserver(update);
    observer.observe(container);
    observer.observe(inline);
    return () => observer.disconnect();
  }, []);

  return { containerRef, inlineRef, fitsInline };
}
