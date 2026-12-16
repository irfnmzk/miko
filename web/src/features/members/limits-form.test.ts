import { describe, expect, it } from "vite-plus/test";

import { limitsFormOf, limitsRequest } from "~/features/members/limits-form";

const form = { credits: "50", bots: "3", cpus: "2.5", memoryGb: "4", computers: "1" };

describe("limits form", () => {
  it("turns the form into a limits request with memory in megabytes", () => {
    expect(limitsRequest(form)).toEqual({
      credits: 50,
      bots: 3,
      cpus: 2.5,
      memoryMb: 4096,
      computers: 1,
    });
  });

  it("allows zero credits to mean no limit", () => {
    expect(limitsRequest({ ...form, credits: "0" })?.credits).toBe(0);
  });

  it("refuses empty, negative or fractional counts", () => {
    expect(limitsRequest({ ...form, credits: "" })).toBeNull();
    expect(limitsRequest({ ...form, cpus: "-1" })).toBeNull();
    expect(limitsRequest({ ...form, bots: "1.5" })).toBeNull();
    expect(limitsRequest({ ...form, computers: "many" })).toBeNull();
  });

  it("fills the form from the current limits", () => {
    const limits = {
      credits: 0,
      bots: 2,
      cpus: 1,
      memoryMb: 1536,
      computers: 1,
      unlimited: false,
      creditsResets: "",
    };
    expect(limitsFormOf(limits)).toEqual({
      credits: "0",
      bots: "2",
      cpus: "1",
      memoryGb: "1.5",
      computers: "1",
    });
  });
});
