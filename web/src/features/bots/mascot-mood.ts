import type { Bot } from "~/api/types";
import { ComputerSleeping } from "~/api/types";
import type { MascotEyes, MascotMouth } from "~/features/bots/mascot-parts";

export type MascotMood = "still" | "idle" | "working" | "needs" | "asleep";

export function moodOfBot(bot: Bot): MascotMood {
  if (bot.needsYou) return "needs";
  if (bot.running) return "working";
  if (bot.computerId !== "" && bot.computer === ComputerSleeping) return "asleep";
  return "idle";
}

export function moodEyes(mood: MascotMood, eyes: MascotEyes): MascotEyes {
  if (mood === "needs") return "big";
  if (mood === "asleep") return "sleepy";
  return eyes;
}

export function moodMouth(mood: MascotMood, mouth: MascotMouth): MascotMouth {
  if (mood === "needs") return "o";
  if (mood === "asleep") return "flat";
  return mouth;
}

export const moodWobbleSeconds: Readonly<Record<MascotMood, number>> = {
  still: 0,
  idle: 9,
  working: 3,
  needs: 2.8,
  asleep: 10,
};
