import type { ReactNode } from "react";

export function KeyHint({ keys, label }: { keys: ReactNode; label: string }) {
  return (
    <kbd className="inline-flex items-center gap-1" data-slot="kbd-group">
      {keys}
      <span>{label}</span>
    </kbd>
  );
}
