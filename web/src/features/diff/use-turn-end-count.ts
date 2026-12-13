import { useState } from "react";

export function useTurnEndCount(running: boolean): number {
  const [previousRunning, setPreviousRunning] = useState(running);
  const [count, setCount] = useState(0);
  if (previousRunning !== running) {
    setPreviousRunning(running);
    if (!running) setCount(count + 1);
  }
  return count;
}
