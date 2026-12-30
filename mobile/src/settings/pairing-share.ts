import { Share } from "react-native";

import type { PairingCode } from "~/api/types";
import { appPairingLink } from "~/features/auth/pairing-text";

export function pairingShareText(server: string, pairing: PairingCode): string {
  return `Pair with ${appPairingLink(server, pairing.code)}. This code expires ${pairing.expiresAt}.`;
}

export async function sharePairingCode(server: string, pairing: PairingCode): Promise<void> {
  await Share.share({ message: pairingShareText(server, pairing) });
}
