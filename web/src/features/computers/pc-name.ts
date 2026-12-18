import { systemOf } from "~/features/auth/pairing-text";

export function pcName(userAgent: string): string {
  const system = systemOf(userAgent);
  return system === null ? "My PC" : `${system} PC`;
}
