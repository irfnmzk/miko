import type { Editor } from "@tiptap/core";
import { useState } from "react";

import type { SlashCommand } from "~/api/types";
import {
  botCommandItems,
  type ComposerCommandItem,
  type MentionTarget,
  pathCommandItems,
  slashCommandItems,
} from "~/features/composer/composer-command-items";
import {
  type ActiveTrigger,
  readActiveTrigger,
  triggerAtPromptStart,
} from "~/features/composer/composer-editor-state";
import { useMentionPaths } from "~/features/composer/use-mention-paths";

export interface ComposerMenu {
  trigger: ActiveTrigger | null;
  items: ComposerCommandItem[];
  activeItem: ComposerCommandItem | null;
  loading: boolean;
  open: boolean;
  highlight: (itemId: string | null) => void;
  nudge: (key: "ArrowDown" | "ArrowUp") => void;
  dismiss: () => void;
  refresh: (editor: Editor) => void;
}

function triggerKey(trigger: ActiveTrigger): string {
  return `${trigger.kind}:${trigger.from}:${trigger.query}`;
}

function menuItems(
  trigger: ActiveTrigger | null,
  paths: readonly string[],
  mentionTargets: readonly MentionTarget[] | undefined,
  slashCommands: readonly SlashCommand[],
  atPromptStart: boolean,
): ComposerCommandItem[] {
  if (trigger === null) return [];
  if (trigger.kind === "path" && mentionTargets)
    return botCommandItems(mentionTargets, trigger.query);
  if (trigger.kind === "path") return pathCommandItems(paths, trigger.query);
  return atPromptStart ? slashCommandItems(slashCommands, trigger.query) : [];
}

export function useComposerMenu(input: {
  sessionId: string | null;
  slashCommands: readonly SlashCommand[];
  mentionTargets?: readonly MentionTarget[];
}): ComposerMenu {
  const [trigger, setTrigger] = useState<ActiveTrigger | null>(null);
  const [atPromptStart, setAtPromptStart] = useState(false);
  const [dismissedKey, setDismissedKey] = useState<string | null>(null);
  const [highlightedId, setHighlightedId] = useState<string | null>(null);
  const mentionsBots = input.mentionTargets !== undefined;
  const mentionsEnabled = input.sessionId !== null || mentionsBots;
  const activeTrigger = trigger?.kind === "path" && !mentionsEnabled ? null : trigger;
  const mentionPaths = useMentionPaths(
    input.sessionId,
    activeTrigger?.kind === "path" && !mentionsBots,
  );
  const items = menuItems(
    activeTrigger,
    mentionPaths.paths,
    input.mentionTargets,
    input.slashCommands,
    atPromptStart,
  );
  const activeItem = items.find((item) => item.id === highlightedId) ?? items[0] ?? null;
  const open = activeTrigger !== null && triggerKey(activeTrigger) !== dismissedKey;

  return {
    trigger: open ? activeTrigger : null,
    items: open ? items : [],
    activeItem: open ? activeItem : null,
    loading: mentionPaths.pending,
    open,
    highlight: setHighlightedId,
    nudge: (key) => {
      if (items.length === 0) return;
      const index = activeItem ? items.indexOf(activeItem) : -1;
      const step = key === "ArrowDown" ? 1 : -1;
      const next = items[(index + step + items.length) % items.length];
      setHighlightedId(next?.id ?? null);
    },
    dismiss: () => {
      if (activeTrigger) setDismissedKey(triggerKey(activeTrigger));
    },
    refresh: (editor) => {
      const next = readActiveTrigger(editor.state);
      setTrigger(next);
      setAtPromptStart(next !== null && triggerAtPromptStart(editor.state, next));
      if (next === null || triggerKey(next) !== dismissedKey) setDismissedKey(null);
    },
  };
}
