import { describe, expect, it } from "vite-plus/test";

import { limitsFormOf, limitsRequest, spendField } from "~/features/members/limits-form";

const form = {
  spend: { kiro: "50", miko: "12.5", claude: "0" },
  bots: "3",
  cpus: "2.5",
  memoryGb: "4",
  computers: "1",
  storageGb: "5",
};

describe("limits form", () => {
  it("turns the form into a limits request with memory and storage in megabytes", () => {
    expect(limitsRequest(form)).toEqual({
      spend: { kiro: 50, miko: 12.5, claude: 0 },
      bots: 3,
      cpus: 2.5,
      memoryMb: 4096,
      computers: 1,
      storageMb: 5120,
    });
  });

  it("allows zero to mean no limit on a harness", () => {
    expect(limitsRequest({ ...form, spend: { kiro: "0" } })?.spend).toEqual({ kiro: 0 });
  });

  it("refuses empty, negative or fractional counts", () => {
    expect(limitsRequest({ ...form, spend: { kiro: "" } })).toBeNull();
    expect(limitsRequest({ ...form, spend: { kiro: "-2" } })).toBeNull();
    expect(limitsRequest({ ...form, cpus: "-1" })).toBeNull();
    expect(limitsRequest({ ...form, bots: "1.5" })).toBeNull();
    expect(limitsRequest({ ...form, computers: "many" })).toBeNull();
    expect(limitsRequest({ ...form, storageGb: "" })).toBeNull();
  });

  it("fills the form from the current limits, with zero for harnesses without one", () => {
    const limits = {
      spend: { kiro: 20 },
      bots: 2,
      cpus: 1,
      memoryMb: 1536,
      computers: 1,
      storageMb: 2560,
      unlimited: false,
      spendResets: "",
    };
    const filled = limitsFormOf(limits);
    expect(spendField(filled, "claude")).toBe("0");
    expect(filled).toEqual({
      spend: { kiro: "20" },
      bots: "2",
      cpus: "1",
      memoryGb: "1.5",
      computers: "1",
      storageGb: "2.5",
    });
  });
});
