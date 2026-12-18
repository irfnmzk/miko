import type { BrowserFrame } from "~/features/computer/browser-state";

export function BrowserPicture({ frame }: { frame: BrowserFrame | null }) {
  if (frame === null) return null;
  return (
    <img
      src={frame.source}
      alt=""
      draggable={false}
      className="pointer-events-none absolute inset-0 size-full object-contain select-none"
    />
  );
}
