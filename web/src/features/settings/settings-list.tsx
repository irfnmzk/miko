import { ChevronRightIcon } from "lucide-react";

import { SettingsCloseButton } from "~/features/settings/settings-close-button";
import { SettingsGroup } from "~/features/settings/settings-section";
import { visibleSettingsSections } from "~/features/settings/settings-sections";
import { attentionCount, useConnectionsStore } from "~/state/connections-store";
import { useIsOwner } from "~/state/me-store";
import { showSettingsSection } from "~/state/settings-store";

export function SettingsList() {
  const attention = attentionCount(useConnectionsStore((state) => state.connections));
  const sections = visibleSettingsSections(useIsOwner());
  return (
    <div className="flex min-h-0 flex-1 flex-col">
      <header className="flex h-14 shrink-0 items-center gap-3 ps-5 pe-2">
        <h1 className="text-2xl font-semibold tracking-tight">Settings</h1>
        <SettingsCloseButton />
      </header>
      <div className="min-h-0 flex-1 overflow-y-auto px-4 pt-2 pb-[calc(env(safe-area-inset-bottom)+1.5rem)]">
        <SettingsGroup label="Settings sections">
          {sections.map(({ section, label, icon: Icon }) => (
            <li key={section}>
              <button
                type="button"
                onClick={() => showSettingsSection(section)}
                className="flex min-h-12 w-full cursor-pointer items-center gap-3 px-4 py-3 text-left outline-none hover:bg-accent focus-visible:bg-accent"
              >
                <Icon aria-hidden className="size-5 shrink-0 text-muted-foreground" />
                <span className="flex-1 text-base text-foreground">{label}</span>
                {section === "connections" && attention > 0 ? (
                  <span
                    aria-label={`${attention} need attention`}
                    className="size-2 shrink-0 rounded-full bg-warning"
                  />
                ) : null}
                <ChevronRightIcon aria-hidden className="size-4 shrink-0 text-muted-foreground" />
              </button>
            </li>
          ))}
        </SettingsGroup>
      </div>
    </div>
  );
}
