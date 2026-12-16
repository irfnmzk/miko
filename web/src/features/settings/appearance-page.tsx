import { MonitorIcon, MoonIcon, SunIcon } from "lucide-react";

import { ToggleGroup } from "~/components/ui/toggle-group";
import { ToggleGroupItem } from "~/components/ui/toggle-group-item";
import { SettingsGroup, SettingsSection } from "~/features/settings/settings-section";
import { setAppearance, toAppearance, useAppearanceStore } from "~/state/appearance-store";

const choices = [
  { appearance: "system", label: "System", icon: MonitorIcon },
  { appearance: "light", label: "Light", icon: SunIcon },
  { appearance: "dark", label: "Dark", icon: MoonIcon },
] as const;

export function AppearancePage() {
  const appearance = useAppearanceStore((state) => state.appearance);
  return (
    <SettingsSection title="Appearance">
      <SettingsGroup label="Appearance">
        <li className="flex flex-wrap items-center justify-between gap-x-4 gap-y-2 px-4 py-3">
          <span className="flex min-w-0 flex-col">
            <span className="text-sm text-foreground">Theme</span>
            <span className="text-xs text-muted-foreground">
              System matches your device. Saved on this device only.
            </span>
          </span>
          <ToggleGroup
            aria-label="Theme"
            value={[appearance]}
            onValueChange={(value: unknown[]) => {
              if (value.length > 0) setAppearance(toAppearance(value[0]));
            }}
          >
            {choices.map((choice) => (
              <ToggleGroupItem key={choice.appearance} value={choice.appearance}>
                <choice.icon aria-hidden />
                {choice.label}
              </ToggleGroupItem>
            ))}
          </ToggleGroup>
        </li>
      </SettingsGroup>
    </SettingsSection>
  );
}
