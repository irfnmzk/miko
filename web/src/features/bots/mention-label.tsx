import type { CSSProperties } from "react";

import { mentionColor } from "~/features/bots/mention-color";
import { useBot } from "~/state/bots-store";

export function MentionLabel({ botId, name }: { botId: string; name: string }) {
  const bot = useBot(botId);
  const color = mentionColor(bot);
  const style: CSSProperties = {
    color,
    backgroundColor: `color-mix(in srgb, ${color} 16%, transparent)`,
  };
  return (
    <span className="rounded px-0.5 font-medium" style={style}>
      @{name}
    </span>
  );
}
