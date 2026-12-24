import type { Bot, HarnessCatalog, HarnessModel, Session } from "~/api/types";
import { effortWord } from "~/features/composer/effort-options";
import {
  findModel,
  type HarnessSelection,
  resolveSelection,
} from "~/features/composer/harness-selection";

export function storedSelection(session: Session | undefined): HarnessSelection | null {
  if (session === undefined || session.harness === "") return null;
  return { harness: session.harness, model: session.model, modelOptions: session.modelOptions };
}

export function currentSelection(
  catalogs: readonly HarnessCatalog[],
  session: Session | undefined,
): HarnessSelection | null {
  const stored = storedSelection(session);
  return catalogs.length > 0 ? resolveSelection(catalogs, stored) : stored;
}

export function selectedModel(
  catalogs: readonly HarnessCatalog[],
  selection: HarnessSelection | null,
): HarnessModel | null {
  if (selection === null) return null;
  return findModel(catalogs, selection.harness, selection.model);
}

export interface ModelControlText {
  harnessId: string;
  logo: string;
  name: string;
  effort: string;
}

export function modelControlText(
  catalogs: readonly HarnessCatalog[],
  session: Session | undefined,
): ModelControlText {
  const selection = currentSelection(catalogs, session);
  if (selection === null) return { harnessId: "", logo: "", name: "Choose model", effort: "" };
  const model = selectedModel(catalogs, selection);
  return {
    harnessId: selection.harness,
    logo: model?.logo ?? "",
    name: model?.name ?? selection.model,
    effort: effortWord(model, selection) ?? "",
  };
}

export function lockedHarnessId(
  session: Session | undefined,
  selection: HarnessSelection | null,
): string | null {
  if (session?.running !== true) return null;
  return storedSelection(session)?.harness ?? selection?.harness ?? null;
}

export function canChangeOptions(bot: Bot | undefined, myId: string): boolean {
  return bot !== undefined && myId !== "" && bot.ownerId === myId;
}
