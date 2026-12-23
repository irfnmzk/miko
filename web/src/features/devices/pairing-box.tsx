import { XIcon } from "lucide-react";

import type { PairingCode } from "~/api/types";
import { Button } from "~/components/ui/button";
import { QrCode } from "~/components/ui/qr-code";
import { appPairingLink, pairingExpiryText, pairingLink } from "~/features/auth/pairing-text";
import { CommandBox } from "~/features/setup/command-box";

export function PairingBox({
  pairing,
  appServer,
  message = "Scan this with the other device, or open the link there.",
  onClose,
}: {
  pairing: PairingCode;
  appServer?: string;
  message?: string;
  onClose: () => void;
}) {
  const link =
    appServer === undefined
      ? pairingLink(location.origin, pairing.code)
      : appPairingLink(appServer, pairing.code);

  return (
    <div className="flex flex-col gap-3 rounded-xl border border-border/60 bg-card/40 p-3">
      <div className="flex items-center justify-between gap-2">
        <p className="text-sm text-foreground">{message}</p>
        <Button size="icon-sm" variant="ghost" aria-label="Hide the link" onClick={onClose}>
          <XIcon />
        </Button>
      </div>
      <div className="flex flex-col items-start gap-3 sm:flex-row sm:items-center">
        <QrCode value={link} title="Pairing link as a QR code" className="shrink-0 rounded-md" />
        <div className="flex w-full min-w-0 flex-1 flex-col gap-2">
          <CommandBox command={link} label="Copy pairing link" />
          <p className="text-xs text-muted-foreground">{pairingExpiryText(pairing.expiresAt)}</p>
        </div>
      </div>
    </div>
  );
}
