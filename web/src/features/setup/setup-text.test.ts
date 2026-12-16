import { describe, expect, it } from "vite-plus/test";

import type { Setup } from "~/api/types";
import { computerAdvice, signInText } from "~/features/setup/setup-text";
import { isAgentReady, isSetupShown } from "~/state/setup-store";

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

  it("says bots still chat where miko can't run a computer yet", () => {
    expect(computerAdvice(setupFixture({ system: "windows" }))).toBe(
      "miko can't run a computer on this system yet. Bots still chat and use their connections, without a browser or shell.",
    );
    const withLaptop = setupFixture({ system: "darwin" });
    withLaptop.computer.otherComputers = 1;
    expect(computerAdvice(withLaptop)).toBe(
      "Your bots can ask for computers on the machines you added.",
    );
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

  it("leaves adding a computer on a server for later", () => {
    const setup = setupFixture({
      computer: { builtIn: false, ready: false, message: "", runtime: "docker", otherComputers: 0 },
    });
    expect(computerAdvice(setup)).toBe(
      "This server doesn't run computers itself. Bots still chat without one; add a machine later in Settings → Computers.",
    );
  });

  it("covers the app until the first check answers and while kiro isn't ready", () => {
    const signedOut = setupFixture();
    expect(isSetupShown(null)).toBe(true);
    expect(isSetupShown(signedOut)).toBe(true);
    expect(isSetupShown({ ...signedOut, agent: { ...signedOut.agent, signedIn: true } })).toBe(
      false,
    );
  });
});
