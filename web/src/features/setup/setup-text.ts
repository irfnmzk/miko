import type { Setup } from "~/api/types";

export function computerAdvice(setup: Setup): string {
  if (!setup.computer.builtIn) return serverComputerAdvice(setup);
  if (setup.computer.ready) return "This machine can run your bots' computers.";
  if (setup.system === "linux") {
    const runtime = setup.computer.runtime.includes("podman") ? "Podman" : "Docker";
    return `${setup.computer.message} Install or start ${runtime}, and miko finds it.`;
  }
  if (setup.computer.otherComputers > 0) {
    return "Your bots can ask for computers on the machines you added.";
  }
  return "miko can't run a computer on this system yet. Bots still chat and use their connections, without a browser or shell.";
}

function serverComputerAdvice(setup: Setup): string {
  if (setup.computer.otherComputers > 0) {
    return "Your bots can ask for computers on the machines you added.";
  }
  return "This server doesn't run computers itself. Bots still chat without one; add a machine later in Settings → Computers.";
}

export function signInText(setup: Setup): string {
  if (setup.agent.signedIn) {
    return setup.agent.account ? `Signed in as ${setup.agent.account}.` : "Signed in.";
  }
  if (!setup.agent.installed) return "Once it's installed, sign in here.";
  return "Run this in a terminal and finish the sign-in in your browser.";
}
