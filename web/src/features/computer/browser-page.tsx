import type { BrowserInput } from "~/api/types";
import type { BrowserFrame } from "~/features/computer/browser-state";
import { BrowserPicture } from "~/features/computer/browser-picture";
import { BrowserStatusLabel } from "~/features/computer/browser-status-label";
import { useBrowserPageInput } from "~/features/computer/use-browser-page-input";

export function BrowserPage({
  frame,
  statusLabel,
  send,
}: {
  frame: BrowserFrame | null;
  statusLabel: string;
  send: (input: BrowserInput) => void;
}) {
  const input = useBrowserPageInput(frame, send);

  return (
    <div
      ref={input.pageRef}
      tabIndex={0}
      role="application"
      aria-label="Browser page"
      className="absolute inset-0 cursor-default outline-none focus-visible:ring-2 focus-visible:ring-inset focus-visible:ring-ring"
      {...input.handlers}
    >
      <BrowserPicture frame={frame} />
      <BrowserStatusLabel label={statusLabel} />
    </div>
  );
}
