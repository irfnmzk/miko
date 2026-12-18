import { Dialog } from "@base-ui/react/dialog";

import { dialogBackdropClassName } from "~/components/ui/dialog-styles";
import { ComputersPage } from "~/features/computers/computers-page";
import { ConnectionsPage } from "~/features/connections/connections-page";
import { AboutPage } from "~/features/settings/about-page";
import { AppearancePage } from "~/features/settings/appearance-page";
import { AccountPage } from "~/features/members/account-page";
import { MembersPage } from "~/features/members/members-page";
import { shownSection } from "~/features/settings/settings-sections";
import { DevicesPage } from "~/features/devices/devices-page";
import { HarnessesPage } from "~/features/harnesses/harnesses-page";
import { SettingsHeader } from "~/features/settings/settings-header";
import { SettingsList } from "~/features/settings/settings-list";
import { SettingsPhoneHeader } from "~/features/settings/settings-phone-header";
import { SettingsNav } from "~/features/settings/settings-nav";
import { VaultPage } from "~/features/vault/vault-page";
import { useIsMobile } from "~/lib/use-is-mobile";
import { useHosting, useIsOwner } from "~/state/me-store";
import { closeSettings, type SettingsSection, useSettingsStore } from "~/state/settings-store";

function SettingsPage({ section }: { section: SettingsSection }) {
  const shown = shownSection(section, useIsOwner(), useHosting());
  if (shown === "account") return <AccountPage />;
  if (shown === "members") return <MembersPage />;
  if (shown === "connections") return <ConnectionsPage />;
  if (shown === "vault") return <VaultPage />;
  if (shown === "computers") return <ComputersPage />;
  if (shown === "harnesses") return <HarnessesPage />;
  if (shown === "devices") return <DevicesPage />;
  if (shown === "appearance") return <AppearancePage />;
  return <AboutPage />;
}

function DesktopSettings({ section }: { section: SettingsSection }) {
  return (
    <>
      <SettingsNav />
      <div className="flex min-h-0 min-w-0 flex-1 flex-col">
        <SettingsHeader />
        <div className="min-h-0 flex-1 overflow-y-auto">
          <div className="mx-auto flex w-full max-w-4xl flex-col gap-8 px-5 pt-6 pb-12 sm:px-6">
            <SettingsPage section={section} />
          </div>
        </div>
      </div>
    </>
  );
}

function PhoneSettings({ section }: { section: SettingsSection }) {
  const showingList = useSettingsStore((state) => state.showingList);
  return (
    <div className="flex min-h-0 min-w-0 flex-1 flex-col pt-[env(safe-area-inset-top)]">
      {showingList ? (
        <SettingsList />
      ) : (
        <>
          <SettingsPhoneHeader />
          <div className="min-h-0 flex-1 overflow-y-auto">
            <div className="flex w-full flex-col gap-8 px-1 pt-5 pb-[calc(env(safe-area-inset-bottom)+3rem)]">
              <SettingsPage section={section} />
            </div>
          </div>
        </>
      )}
    </div>
  );
}

export function SettingsModal() {
  const open = useSettingsStore((state) => state.open);
  const section = useSettingsStore((state) => state.section);
  const isMobile = useIsMobile();

  return (
    <Dialog.Root
      open={open}
      onOpenChange={(next) => {
        if (!next) closeSettings();
      }}
    >
      <Dialog.Portal>
        <Dialog.Backdrop forceRender className={dialogBackdropClassName} />
        <Dialog.Viewport className="fixed inset-0 max-md:bottom-auto max-md:h-[var(--visual-viewport-height,100dvh)] z-[55] flex items-center justify-center [-webkit-app-region:no-drag] sm:p-6 lg:p-10">
          <Dialog.Popup
            aria-label="Settings"
            className="relative flex size-full min-h-0 min-w-0 overflow-hidden bg-background text-foreground outline-none transition-[opacity,scale] duration-150 ease-out data-ending-style:scale-[0.985] data-ending-style:opacity-0 data-starting-style:scale-[0.985] data-starting-style:opacity-0 sm:max-h-[60rem] sm:max-w-[80rem] sm:rounded-2xl sm:border sm:shadow-2xl/40"
          >
            {isMobile ? <PhoneSettings section={section} /> : <DesktopSettings section={section} />}
          </Dialog.Popup>
        </Dialog.Viewport>
      </Dialog.Portal>
    </Dialog.Root>
  );
}
