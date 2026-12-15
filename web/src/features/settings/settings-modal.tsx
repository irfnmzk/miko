import { Dialog } from "@base-ui/react/dialog";

import { dialogBackdropClassName } from "~/components/ui/dialog-styles";
import { ComputersPage } from "~/features/computers/computers-page";
import { ConnectionsPage } from "~/features/connections/connections-page";
import { AboutPage } from "~/features/settings/about-page";
import { SettingsHeader } from "~/features/settings/settings-header";
import { SettingsNav } from "~/features/settings/settings-nav";
import { closeSettings, type SettingsSection, useSettingsStore } from "~/state/settings-store";

function SettingsPage({ section }: { section: SettingsSection }) {
  if (section === "connections") return <ConnectionsPage />;
  if (section === "computers") return <ComputersPage />;
  return <AboutPage />;
}

export function SettingsModal() {
  const open = useSettingsStore((state) => state.open);
  const section = useSettingsStore((state) => state.section);

  return (
    <Dialog.Root
      open={open}
      onOpenChange={(next) => {
        if (!next) closeSettings();
      }}
    >
      <Dialog.Portal>
        <Dialog.Backdrop forceRender className={dialogBackdropClassName} />
        <Dialog.Viewport className="fixed inset-0 z-50 flex items-center justify-center [-webkit-app-region:no-drag] sm:p-6 lg:p-10">
          <Dialog.Popup
            aria-label="Settings"
            className="relative flex size-full min-h-0 min-w-0 overflow-hidden bg-background text-foreground outline-none transition-[opacity,scale] duration-150 ease-out data-ending-style:scale-[0.985] data-ending-style:opacity-0 data-starting-style:scale-[0.985] data-starting-style:opacity-0 sm:max-h-[60rem] sm:max-w-[80rem] sm:rounded-2xl sm:border sm:shadow-2xl/40"
          >
            <SettingsNav />
            <div className="flex min-h-0 min-w-0 flex-1 flex-col">
              <SettingsHeader />
              <div className="min-h-0 flex-1 overflow-y-auto">
                <div className="mx-auto flex w-full max-w-4xl flex-col gap-8 px-5 pt-6 pb-12 sm:px-6">
                  <SettingsPage section={section} />
                </div>
              </div>
            </div>
          </Dialog.Popup>
        </Dialog.Viewport>
      </Dialog.Portal>
    </Dialog.Root>
  );
}
