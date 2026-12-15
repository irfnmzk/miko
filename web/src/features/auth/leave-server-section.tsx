import { ArrowLeftIcon } from "lucide-react";

import { Button } from "~/components/ui/button";
import { sendWindowAction } from "~/features/desktop/desktop-bridge";
import { isServerMode, useDeviceStore } from "~/state/device-store";

export function LeaveServerSection() {
  const device = useDeviceStore((store) => store.device);
  if (device === null || !isServerMode(device)) return null;

  return (
    <section className="flex flex-col gap-2">
      <h2 className="text-sm font-medium">Use another server, or run miko here</h2>
      <p className="text-sm text-muted-foreground">This app is set to {device.server}.</p>
      <div>
        <Button type="button" variant="outline" onClick={() => sendWindowAction("leave-server")}>
          <ArrowLeftIcon />
          Back to the start page
        </Button>
      </div>
    </section>
  );
}
