export interface CLIHarness {
  id: string;
  name: string;
  costUnit: string;
  signsInWith: string;
  spendNote: string;
}

export const cliHarnesses: CLIHarness[] = [
  {
    id: "claude",
    name: "Claude Code",
    costUnit: "usd",
    signsInWith: "your Claude plan",
    spendNote:
      "Dollars are Claude Code's own count at API prices. Your plan is billed at its flat price.",
  },
  {
    id: "codex",
    name: "Codex",
    costUnit: "tokens",
    signsInWith: "your ChatGPT account",
    spendNote: "Tokens are what Codex reports for each turn. Your plan is billed at its own price.",
  },
  {
    id: "antigravity",
    name: "Antigravity",
    costUnit: "tokens",
    signsInWith: "your Google account",
    spendNote:
      "Tokens are what Antigravity reports for each turn. Your plan is billed at its own price.",
  },
];

export function cliHarnessOf(harnessId: string): CLIHarness | undefined {
  return cliHarnesses.find((harness) => harness.id === harnessId);
}
