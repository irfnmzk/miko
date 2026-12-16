import { describe, expect, it } from "vite-plus/test";

import { isComputerName, sizeFormOf, sizeNumbers } from "~/features/computers/computer-form";

describe("computer form", () => {
  it("takes names the bots can type: lowercase, digits and dashes", () => {
    expect(isComputerName("builds")).toBe(true);
    expect(isComputerName("web-2")).toBe(true);
    expect(isComputerName("Builds Box")).toBe(false);
    expect(isComputerName("-builds")).toBe(false);
  });

  it("reads CPUs and gigabytes and refuses junk", () => {
    expect(sizeNumbers({ cpus: "1.5", memoryGb: "2.5" })).toEqual({ cpus: 1.5, memoryMb: 2560 });
    expect(sizeNumbers({ cpus: "two", memoryGb: "4" })).toBeNull();
    expect(sizeNumbers({ cpus: "0", memoryGb: "4" })).toBeNull();
  });

  it("shows a computer's current size in the form", () => {
    expect(sizeFormOf(2, 4096)).toEqual({ cpus: "2", memoryGb: "4" });
  });
});
