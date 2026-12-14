import { useEffect, useState } from "react";

import { windowStateEvent } from "~/features/desktop/desktop-bridge";
import { readMaximised } from "~/features/desktop/window-state";

export function useWindowMaximised(): boolean {
  const [maximised, setMaximised] = useState(false);

  useEffect(() => {
    const onState = (event: Event) => {
      if (event instanceof CustomEvent) setMaximised(readMaximised(event.detail));
    };
    window.addEventListener(windowStateEvent, onState);
    return () => window.removeEventListener(windowStateEvent, onState);
  }, []);

  return maximised;
}
