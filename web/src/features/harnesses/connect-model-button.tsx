import { PlugIcon } from "lucide-react";

import { Button } from "~/components/ui/button";
import { openConnectModel } from "~/state/settings-store";

export function ConnectModelButton({ size }: { size?: "sm" | "default" }) {
  return (
    <Button size={size} onClick={openConnectModel}>
      <PlugIcon />
      Connect a model
    </Button>
  );
}
