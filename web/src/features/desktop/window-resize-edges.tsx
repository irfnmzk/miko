import { resizeEdges, startResize } from "~/features/desktop/resize-edges";
import { cn } from "~/lib/utils";

export function WindowResizeEdges() {
  return (
    <>
      {resizeEdges.map(({ edge, className }) => (
        <div
          key={edge}
          aria-hidden
          className={cn("fixed z-80", className)}
          onMouseDown={(event) => startResize(event, edge)}
          data-no-window-drag
        />
      ))}
    </>
  );
}
