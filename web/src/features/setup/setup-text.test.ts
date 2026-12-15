import { describe, expect, it } from "vite-plus/test";

import type { Setup } from "~/api/types";
import { computerAdvice, computerButtonLabel, signInText } from "~/features/setup/setup-text";
import { isAgentReady } from "~/state/setup-store";

function setupFixture(patch: Partial<Setup> = {}): Setup {
  return {
    system: "linux",
    agent: {
      name: "Kiro",
      installed: true,
      signedIn: false,
      account: "",
      installCommand: "curl -fsSL https://cli.kiro.dev/install | bash",
      signInCommand: "kiro-cli login",
    },
    computer: {
      builtIn: true,
      ready: false,
      message: "Docker is installed but not running.",
      runtime: "docker",
      otherComputers: 0,
    },
    ...patch,
  };
}

describe("setup", () => {
  it("is ready only when the agent is installed and signed in", () => {
    const signedOut = setupFixture();
    expect(isAgentReady(signedOut)).toBe(false);
    expect(isAgentReady({ ...signedOut, agent: { ...signedOut.agent, signedIn: true } })).toBe(
      true,
    );
  });

  it("tells Linux users to start their container runtime", () => {
    expect(computerAdvice(setupFixture())).toBe(
      "Docker is installed but not running. Install or start Docker, and miko finds it.",
    );
  });

  it("offers another computer where miko can't run one yet", () => {
    expect(computerAdvice(setupFixture({ system: "windows" }))).toContain(
      "Add another computer over SSH",
    );
    const withLaptop = setupFixture({ system: "darwin" });
    withLaptop.computer.otherComputers = 1;
    expect(computerAdvice(withLaptop)).toBe("Your bots can use the computers you added.");
  });

  it("asks to install before signing in", () => {
    const missing = setupFixture();
    missing.agent.installed = false;
    expect(signInText(missing)).toBe("Once it's installed, sign in here.");
  });

  it("names the signed-in account", () => {
    const signedIn = setupFixture();
    signedIn.agent.signedIn = true;
    signedIn.agent.account = "you@example.com";
    expect(signInText(signedIn)).toBe("Signed in as you@example.com.");
  });

  it("asks a server without a built-in computer to add one", () => {
    const setup = setupFixture({
      computer: { builtIn: false, ready: false, message: "", runtime: "docker", otherComputers: 0 },
    });
    expect(computerAdvice(setup)).toBe(
      "This server doesn't run a computer itself. Add one over SSH, or use your desktop app as one. Bots still chat without it.",
    );
    expect(computerButtonLabel(setup)).toBe("Add a computer");
  });
});
