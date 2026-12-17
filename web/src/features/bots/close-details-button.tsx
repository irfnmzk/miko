import { XIcon } from "lucide-react";

import { Button } from "~/components/ui/button";
import { closeBotDetails } from "~/state/bot-details-store";

export function CloseDetailsButton() {
  return (
    <Button
      size="icon-sm"
      variant="ghost"
      aria-label="Close details"
      title="Close details"
      className="shrink-0 [-webkit-app-region:no-drag]"
      onClick={closeBotDetails}
    >
      <XIcon />
    </Button>
  );
}
