import type { Computer } from "~/api/types";
import { ErrorBotsWorking, ErrorNeedsForce } from "~/api/types";

export type DeleteStep = "confirm" | "stop-bots" | "force";

export function deleteStepFor(code: string): DeleteStep | null {
  if (code === ErrorBotsWorking) return "stop-bots";
  if (code === ErrorNeedsForce) return "force";
  return null;
}

export function deleteDescription(computer: Computer): string {
  const count = computer.botIds.length;
  if (count === 1) {
    return "1 bot uses this computer. Its files are saved and come back when it gets a new computer.";
  }
  if (count > 1) {
    return `${count} bots use this computer. Their files are saved and come back when they get a new computer.`;
  }
  if (computer.pc) return "miko forgets this PC. Files on it stay there.";
  if (computer.standalone)
    return "miko forgets this computer. Stop its container where you started it.";
  return "Its container and files are removed.";
}

export function stepDescription(step: DeleteStep, computer: Computer, reason: string): string {
  if (step === "stop-bots") {
    return `${reason} Stopping cuts its current work short, then the computer is deleted.`;
  }
  if (step === "force") {
    return `${reason} Deleting anyway gives its bots their last save back; anything newer is lost.`;
  }
  return deleteDescription(computer);
}

export function confirmLabel(step: DeleteStep): string {
  if (step === "stop-bots") return "Stop and delete";
  if (step === "force") return "Delete anyway";
  return "Delete";
}
