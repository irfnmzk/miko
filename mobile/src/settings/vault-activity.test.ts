import { describe, expect, it } from "vite-plus/test";

import type { SecretUse, Vault } from "~/api/types";

import { isNearActivityEnd, mergeVaultActivity, reconcileVault } from "@/settings/vault-activity";

function activity(id: string, createdAt: string): SecretUse {
  return {
    id,
    secretName: `secret-${id}`,
    botId: "bot",
    kind: "use",
    approval: "approved",
    createdAt,
  };
}

function vault(activityEntries: SecretUse[], hasOlderActivity: boolean): Vault {
  return { secrets: [], bots: [], activity: activityEntries, hasOlderActivity };
}

describe("mergeVaultActivity", () => {
  it("keeps each activity entry once in newest-first order across pages", () => {
    const merged = mergeVaultActivity(
      [activity("five", "2027-01-01T00:05:00Z"), activity("four", "2027-01-01T00:04:00Z")],
      [activity("four", "2027-01-01T00:04:00Z"), activity("three", "2027-01-01T00:03:00Z")],
    );

    expect(merged.map((entry) => entry.id)).toEqual(["five", "four", "three"]);
  });

  it("rebuilds a stale retained cache from a non-overlapping first page", () => {
    const reconciled = reconcileVault(
      vault(
        [
          activity("five", "2027-01-01T00:05:00Z"),
          activity("four", "2027-01-01T00:04:00Z"),
          activity("three", "2027-01-01T00:03:00Z"),
        ],
        false,
      ),
      vault(
        [
          activity("ten", "2027-01-01T00:10:00Z"),
          activity("nine", "2027-01-01T00:09:00Z"),
          activity("eight", "2027-01-01T00:08:00Z"),
        ],
        true,
      ),
    );

    if (reconciled === null) throw new Error("Expected reconciled vault.");
    expect(reconciled.activity.map((entry) => entry.id)).toEqual(["ten", "nine", "eight"]);
    expect(reconciled.hasOlderActivity).toBe(true);
  });

  it("reconciles a refresh without discarding older loaded pages", () => {
    const reconciled = reconcileVault(
      vault(
        [
          activity("five", "2027-01-01T00:05:00Z"),
          activity("four", "2027-01-01T00:04:00Z"),
          activity("three", "2027-01-01T00:03:00Z"),
        ],
        true,
      ),
      vault(
        [activity("six", "2027-01-01T00:06:00Z"), activity("five", "2027-01-01T00:05:00Z")],
        true,
      ),
    );

    if (reconciled === null) throw new Error("Expected reconciled vault.");
    expect(reconciled.activity.map((entry) => entry.id)).toEqual(["six", "five", "four", "three"]);
    expect(reconciled.hasOlderActivity).toBe(true);
  });
});

describe("isNearActivityEnd", () => {
  it("triggers only when a user scroll reaches the activity threshold", () => {
    expect(isNearActivityEnd(100, 400, 1_000)).toBe(false);
    expect(isNearActivityEnd(450, 400, 1_000)).toBe(true);
  });
});
