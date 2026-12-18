import { ArrowLeftIcon } from "lucide-react";

import { Button } from "~/components/ui/button";
import { sendWindowAction } from "~/features/desktop/desktop-bridge";
import { isServerMode, useDeviceStore } from "~/state/device-store";

export function LeaveServerSection() {
  const device = useDeviceStore((store) => store.device);
  if (device === null || !isServerMode(device)) return null;

  return (
    <section className="flex flex-col gap-2">
      <h2 className="text-subheading">Use another workspace</h2>
      <p className="text-sm text-muted-foreground">
        {device.server} stays in your workspaces. Paste a new pairing link above to sign in again.
      </p>
      <div>
        <Button type="button" variant="outline" onClick={() => sendWindowAction("leave-server")}>
          <ArrowLeftIcon />
          Back
        </Button>
      </div>
    </section>
  );
}
