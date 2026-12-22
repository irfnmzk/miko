import { describe, expect, it } from "vite-plus/test";

import { amountText, formatSpend, unitWord } from "~/features/harnesses/spend-format";

describe("spend amounts", () => {
  it("shows dollars with a dollar sign and no unit word", () => {
    expect(amountText("usd", 3)).toBe("$3.00");
  });

  it("shows tokens shortened, with the word tokens", () => {
    expect(formatSpend("tokens", 1_250_000)).toBe(
      new Intl.NumberFormat(undefined, { notation: "compact", maximumFractionDigits: 1 }).format(
        1_250_000,
      ),
    );
    expect(amountText("tokens", 900)).toBe("900 tokens");
  });

  it("names each unit for limit fields", () => {
    expect(unitWord("usd")).toBe("dollars");
    expect(unitWord("tokens")).toBe("tokens");
    expect(unitWord("credits")).toBe("credits");
  });
});
