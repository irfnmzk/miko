import { isDesktopWindow } from "~/features/desktop/desktop-bridge";
import { useDesktopWindow } from "~/features/desktop/use-desktop-window";
import { useWindowMaximised } from "~/features/desktop/use-window-maximised";
import { WindowControls } from "~/features/desktop/window-controls";
import { WindowResizeEdges } from "~/features/desktop/window-resize-edges";

export function DesktopWindowFrame() {
  useDesktopWindow();
  const maximised = useWindowMaximised();

  if (!isDesktopWindow()) return null;

  return (
    <>
      <WindowControls maximised={maximised} />
      {maximised ? null : <WindowResizeEdges />}
    </>
  );
}
