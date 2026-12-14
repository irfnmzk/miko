import {
  everyoneMentionName,
  type MentionTarget,
} from "~/features/composer/composer-command-items";

export type MentionPart =
  | { kind: "text"; start: number; text: string }
  | { kind: "mention"; start: number; botId: string; name: string };

function endsName(text: string, index: number): boolean {
  const next = text[index];
  return next === undefined || !/[\p{L}\p{N}_-]/u.test(next);
}

function startsWord(text: string, index: number): boolean {
  const previous = text[index - 1];
  return previous === undefined || /[\s([{"']/u.test(previous);
}

function matchAt(text: string, index: number, targets: MentionTarget[]): MentionTarget | null {
  const rest = text.slice(index + 1).toLowerCase();
  for (const target of targets) {
    const name = target.name.toLowerCase();
    if (rest.startsWith(name) && endsName(text, index + 1 + name.length)) return target;
  }
  return null;
}

export function mentionParts(text: string, members: readonly MentionTarget[]): MentionPart[] {
  if (members.length === 0) return [{ kind: "text", start: 0, text }];
  const everyone: MentionTarget = { botId: "", name: everyoneMentionName, description: "" };
  const targets = [...members, everyone].toSorted(
    (left, right) => right.name.length - left.name.length,
  );
  const parts: MentionPart[] = [];
  let plainStart = 0;
  let index = 0;
  while (index < text.length) {
    const target =
      text[index] === "@" && startsWord(text, index) ? matchAt(text, index, targets) : null;
    if (target === null) {
      index += 1;
      continue;
    }
    if (index > plainStart)
      parts.push({ kind: "text", start: plainStart, text: text.slice(plainStart, index) });
    const name = text.slice(index + 1, index + 1 + target.name.length);
    parts.push({ kind: "mention", start: index, botId: target.botId, name });
    index += 1 + target.name.length;
    plainStart = index;
  }
  if (plainStart < text.length)
    parts.push({ kind: "text", start: plainStart, text: text.slice(plainStart) });
  return parts;
}
