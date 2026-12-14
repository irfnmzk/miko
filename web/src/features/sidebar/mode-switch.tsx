import { BotIcon, HammerIcon } from "lucide-react";

import { ToggleGroup } from "~/components/ui/toggle-group";
import { ToggleGroupItem } from "~/components/ui/toggle-group-item";
import { type SidebarView, showSidebarView } from "~/state/sidebar-view-store";

type Mode = "bots" | "build";

function modeOf(view: SidebarView): Mode {
  return view === "build" ? "build" : "bots";
}

function isMode(value: unknown): value is Mode {
  return value === "bots" || value === "build";
}

export function ModeSwitch({ view }: { view: SidebarView }) {
  return (
    <div className="shrink-0 px-(--sidebar-content-inset) pb-2">
      <ToggleGroup
        aria-label="Mode"
        variant="segmented"
        className="w-full"
        value={[modeOf(view)]}
        onValueChange={(value: unknown[]) => {
          const next = value[0];
          if (isMode(next)) showSidebarView(next);
        }}
      >
        <ToggleGroupItem value="bots" className="flex-1 gap-1.5">
          <BotIcon className="size-3.5" />
          Bots
        </ToggleGroupItem>
        <ToggleGroupItem value="build" className="flex-1 gap-1.5">
          <HammerIcon className="size-3.5" />
          Build
        </ToggleGroupItem>
      </ToggleGroup>
    </div>
  );
}
