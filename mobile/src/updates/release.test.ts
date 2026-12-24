import { describe, expect, it } from "vite-plus/test";

import { apkChecksum, isNewer, readLatestRelease } from "@/updates/release";

const hash = "a".repeat(64);

describe("isNewer", () => {
  it("is true when the release has a higher version than the app", () => {
    expect(isNewer("v0.1.29", "0.1.28")).toBe(true);
    expect(isNewer("v0.2.0", "0.1.99")).toBe(true);
  });

  it("is false for the same or an older version", () => {
    expect(isNewer("v0.1.28", "0.1.28")).toBe(false);
    expect(isNewer("v0.1.27", "0.1.28")).toBe(false);
  });

  it("is false when either version is not a plain release number", () => {
    expect(isNewer("v0.1.29-rc.1", "0.1.28")).toBe(false);
    expect(isNewer("v0.1.29", "")).toBe(false);
  });
});

describe("readLatestRelease", () => {
  it("finds the app and the checksums among the assets", () => {
    const release = readLatestRelease({
      tag_name: "v0.1.29",
      assets: [
        { name: "miko-desktop.deb", browser_download_url: "https://example.com/deb" },
        { name: "miko-android.apk", browser_download_url: "https://example.com/apk" },
        { name: "checksums.txt", browser_download_url: "https://example.com/sums" },
      ],
    });
    expect(release).toEqual({
      version: "v0.1.29",
      apkUrl: "https://example.com/apk",
      checksumsUrl: "https://example.com/sums",
    });
  });

  it("is null when the release has no app yet", () => {
    const release = readLatestRelease({
      tag_name: "v0.1.29",
      assets: [{ name: "checksums.txt", browser_download_url: "https://example.com/sums" }],
    });
    expect(release).toBeNull();
  });
});

describe("apkChecksum", () => {
  it("reads the app's hash from a sha256sum list", () => {
    const list = `${"b".repeat(64)}  miko-desktop.deb\n${hash.toUpperCase()}  miko-android.apk\n`;
    expect(apkChecksum(list)).toBe(hash);
  });

  it("is null when the app is not listed", () => {
    expect(apkChecksum(`${hash}  miko-desktop.deb\n`)).toBeNull();
  });
});
