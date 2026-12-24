import {
  apkChecksum,
  type AvailableUpdate,
  isNewer,
  latestReleaseUrl,
  readLatestRelease,
} from "@/updates/release";

async function fetchJson(url: string): Promise<unknown> {
  const response = await fetch(url, { headers: { Accept: "application/vnd.github+json" } });
  if (!response.ok) throw new Error(`fetch latest release: ${response.status}`);
  return response.json();
}

async function fetchText(url: string): Promise<string> {
  const response = await fetch(url);
  if (!response.ok) throw new Error(`fetch checksums: ${response.status}`);
  return response.text();
}

export async function checkForUpdate(running: string): Promise<AvailableUpdate | null> {
  const release = readLatestRelease(await fetchJson(latestReleaseUrl));
  if (release === null || !isNewer(release.version, running)) return null;
  const sha256 = apkChecksum(await fetchText(release.checksumsUrl));
  if (sha256 === null) return null;
  return { version: release.version, apkUrl: release.apkUrl, sha256 };
}
