import type { Sharing } from "~/api/types";

export const tailscaleDownload = "https://tailscale.com/download";
export const tailscaleDNSSettings = "https://login.tailscale.com/admin/dns";

export function phoneSharingText(sharing: Sharing | null): string {
  if (sharing === null) return "Checking Tailscale…";
  if (sharing.problem !== "") return sharing.problem;
  switch (sharing.tailscale) {
    case "missing":
      return "Install Tailscale on this PC and your phone, and sign in to both with the same account.";
    case "stopped":
      return "Tailscale isn't running or isn't signed in on this PC.";
    case "no-magic-dns":
      return "Turn on MagicDNS for your tailnet so your phone can reach this PC by name.";
  }
  if (!sharing.on) return "Lets the miko app on your phone open this workspace over Tailscale.";
  if (sharing.address === "") return "Starting…";
  return `Your phone reaches this PC at ${sharing.address}.`;
}

export function phoneSharingHelp(sharing: Sharing | null): { label: string; href: string } | null {
  if (sharing?.tailscale === "missing") return { label: "Get Tailscale", href: tailscaleDownload };
  if (sharing?.tailscale === "no-magic-dns") {
    return { label: "Open DNS settings", href: tailscaleDNSSettings };
  }
  return null;
}

export function canPairPhone(sharing: Sharing | null): boolean {
  return sharing !== null && sharing.on && sharing.address !== "";
}
