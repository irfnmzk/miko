type KeyboardLayoutMap = Pick<ReadonlyMap<string, string>, "get">;

interface KeyboardLayoutSource extends Partial<
  Pick<EventTarget, "addEventListener" | "removeEventListener">
> {
  getLayoutMap(): Promise<KeyboardLayoutMap>;
}

let keyboardLayoutMap: KeyboardLayoutMap | undefined;

export function getKeyboardLayoutMap() {
  return keyboardLayoutMap;
}

export function trackKeyboardLayout(
  keyboard = (navigator as Navigator & { keyboard?: KeyboardLayoutSource }).keyboard,
  focusTarget: EventTarget = window,
) {
  let revision = 0;
  const refresh = async (clearMap: boolean) => {
    const request = ++revision;
    if (clearMap) keyboardLayoutMap = undefined;
    try {
      const layout = await keyboard?.getLayoutMap();
      if (request === revision) keyboardLayoutMap = layout;
    } catch {
      return;
    }
  };
  const onLayoutChange = () => void refresh(true);
  const onFocus = () => void refresh(false);
  void refresh(true);
  keyboard?.addEventListener?.("layoutchange", onLayoutChange);
  focusTarget.addEventListener("focus", onFocus);
  return () => {
    revision++;
    keyboardLayoutMap = undefined;
    keyboard?.removeEventListener?.("layoutchange", onLayoutChange);
    focusTarget.removeEventListener("focus", onFocus);
  };
}
