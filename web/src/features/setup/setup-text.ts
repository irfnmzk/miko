import type { Setup } from "~/api/types";

export function computerAdvice(setup: Setup): string {
  if (!setup.computer.builtIn) return serverComputerAdvice(setup);
  if (setup.computer.ready) return "This machine can run the bots' computer.";
  if (setup.system === "linux") {
    const runtime = setup.computer.runtime.includes("podman") ? "Podman" : "Docker";
    return `${setup.computer.message} Install or start ${runtime}, and miko finds it.`;
  }
  if (setup.computer.otherComputers > 0) {
    return "Your bots can use the computers you added.";
  }
  return "miko can't run a computer on this system yet. Add another computer over SSH, or skip it: bots still chat and use their connections, without a browser or shell.";
}

function serverComputerAdvice(setup: Setup): string {
  if (setup.computer.otherComputers > 0) return "Your bots can use the computers you added.";
  return "This server doesn't run a computer itself. Add one over SSH, or use your desktop app as one. Bots still chat without it.";
}

export function computerButtonLabel(setup: Setup): string {
  return setup.computer.builtIn ? "Add another computer" : "Add a computer";
}

export function signInText(setup: Setup): string {
  if (setup.agent.signedIn) {
    return setup.agent.account ? `Signed in as ${setup.agent.account}.` : "Signed in.";
  }
  if (!setup.agent.installed) return "Once it's installed, sign in here.";
  return "Run this in a terminal and finish the sign-in in your browser.";
}
