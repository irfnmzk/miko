import { useState } from "react";

import { useMediaQuery } from "~/lib/use-media-query";

export function useTouchScreenTools() {
  const touch = useMediaQuery("(pointer: coarse)");
  const [zoomed, setZoomed] = useState(false);

  return { touch, zoomed: touch && zoomed, toggleZoom: () => setZoomed(!zoomed) };
}
