import { Dialog } from "@base-ui/react/dialog";
import { XIcon } from "lucide-react";

import { Button } from "~/components/ui/button";

export function SettingsCloseButton() {
  return (
    <Dialog.Close
      aria-label="Close settings"
      className="ms-auto"
      render={<Button size="icon-sm" variant="ghost" />}
    >
      <XIcon />
    </Dialog.Close>
  );
}
