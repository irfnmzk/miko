export const latestReleaseUrl = "https://api.github.com/repos/irfnmzk/miko/releases/latest";

const apkName = "miko-android.apk";
const checksumsName = "checksums.txt";

export interface LatestRelease {
  version: string;
  apkUrl: string;
  checksumsUrl: string;
}

export interface AvailableUpdate {
  version: string;
  apkUrl: string;
  sha256: string;
}

interface ReleaseAsset {
  name?: unknown;
  browser_download_url?: unknown;
}

function releaseNumbers(version: string): [number, number, number] | null {
  const match = /^v?(\d+)\.(\d+)\.(\d+)$/.exec(version);
  if (match === null) return null;
  return [Number(match[1]), Number(match[2]), Number(match[3])];
}

export function isNewer(candidate: string, running: string): boolean {
  const candidateNumbers = releaseNumbers(candidate);
  const runningNumbers = releaseNumbers(running);
  if (candidateNumbers === null || runningNumbers === null) return false;
  const [major, minor, patch] = candidateNumbers;
  const [runningMajor, runningMinor, runningPatch] = runningNumbers;
  if (major !== runningMajor) return major > runningMajor;
  if (minor !== runningMinor) return minor > runningMinor;
  return patch > runningPatch;
}

function assetUrl(assets: ReleaseAsset[], name: string): string | null {
  const asset = assets.find((candidate) => candidate.name === name);
  return typeof asset?.browser_download_url === "string" ? asset.browser_download_url : null;
}

export function readLatestRelease(body: unknown): LatestRelease | null {
  if (typeof body !== "object" || body === null) return null;
  const release = body as { tag_name?: unknown; assets?: unknown };
  if (typeof release.tag_name !== "string" || !Array.isArray(release.assets)) return null;
  const apkUrl = assetUrl(release.assets, apkName);
  const checksumsUrl = assetUrl(release.assets, checksumsName);
  if (apkUrl === null || checksumsUrl === null) return null;
  return { version: release.tag_name, apkUrl, checksumsUrl };
}

export function apkChecksum(checksums: string): string | null {
  for (const line of checksums.split("\n")) {
    const match = /^([0-9a-f]{64})\s+\*?(\S+)$/i.exec(line.trim());
    if (match?.[2] === apkName && match[1] !== undefined) return match[1].toLowerCase();
  }
  return null;
}
