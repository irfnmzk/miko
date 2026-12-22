import { Button } from "~/components/ui/button";
import { sendWindowAction } from "~/features/desktop/desktop-bridge";
import { updateStatus } from "~/features/settings/update-status";
import type { AvailableUpdate } from "~/state/device-store";

export function UpdateRow({ update }: { update: AvailableUpdate }) {
  const status = updateStatus(update);
  return (
    <li className="flex items-center justify-between gap-4 px-4 py-3 text-sm">
      <div className="flex min-w-0 flex-col gap-0.5">
        <span className="text-foreground">{status.title}</span>
        {status.detail ? (
          <span className="text-xs text-muted-foreground">{status.detail}</span>
        ) : null}
      </div>
      {status.action === "update" ? (
        <Button size="sm" variant="outline" onClick={() => sendWindowAction("install-update")}>
          {status.actionLabel}
        </Button>
      ) : null}
      {status.action === "download" ? (
        <a
          className="text-xs text-muted-foreground underline"
          href={status.link}
          target="_blank"
          rel="noreferrer"
        >
          {status.actionLabel}
        </a>
      ) : null}
    </li>
  );
}
