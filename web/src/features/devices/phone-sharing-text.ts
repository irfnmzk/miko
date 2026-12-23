import {
  SharingHomeNetwork,
  SharingTailscale,
  type Sharing,
  type SharingNetwork,
} from "~/api/types";

export const tailscaleDownload = "https://tailscale.com/download";
export const tailscaleDNSSettings = "https://login.tailscale.com/admin/dns";

export const sharingNetworks: { network: SharingNetwork; label: string }[] = [
  { network: SharingHomeNetwork, label: "Home network" },
  { network: SharingTailscale, label: "Tailscale" },
];

function overTailscale(sharing: Sharing): boolean {
  return sharing.network === SharingTailscale;
}

export function networkReady(sharing: Sharing | null): sharing is Sharing {
  if (sharing === null) return false;
  if (overTailscale(sharing)) return sharing.tailscale === "ready";
  return sharing.homeAddress !== "";
}

export function phoneSharingText(sharing: Sharing | null): string {
  if (sharing === null) return "Checking phone access…";
  if (sharing.problem !== "") return sharing.problem;
  if (!networkReady(sharing)) return notReadyText(sharing);
  if (!sharing.on) return offText(sharing);
  if (sharing.address === "") return "Starting…";
  return `Your phone reaches this PC at ${sharing.address}.`;
}

function notReadyText(sharing: Sharing): string {
  if (!overTailscale(sharing)) return "This PC isn't connected to a home or office network.";
  switch (sharing.tailscale) {
    case "missing":
      return "Install Tailscale on this PC and your phone, and sign in to both with the same account.";
    case "no-magic-dns":
      return "Turn on MagicDNS for your tailnet so your phone can reach this PC by name.";
  }
  return "Tailscale isn't running or isn't signed in on this PC.";
}

function offText(sharing: Sharing): string {
  if (overTailscale(sharing)) {
    return "Lets the miko app on your phone open this workspace over Tailscale, from anywhere.";
  }
  return "Lets the miko app on your phone open this workspace while both are on the same Wi-Fi. Traffic isn't encrypted, so use it on networks you trust.";
}

export function phoneSharingHelp(sharing: Sharing | null): { label: string; href: string } | null {
  if (sharing === null || !overTailscale(sharing)) return null;
  if (sharing.tailscale === "missing") return { label: "Get Tailscale", href: tailscaleDownload };
  if (sharing.tailscale === "no-magic-dns") {
    return { label: "Open DNS settings", href: tailscaleDNSSettings };
  }
  return null;
}

export function canPairPhone(sharing: Sharing | null): boolean {
  return sharing !== null && sharing.on && sharing.address !== "";
}
