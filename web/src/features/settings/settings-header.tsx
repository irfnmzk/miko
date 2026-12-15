import { Dialog } from "@base-ui/react/dialog";
import { XIcon } from "lucide-react";
import { Fragment } from "react";

import { Button } from "~/components/ui/button";
import { settingsCrumbs } from "~/features/settings/settings-breadcrumb";
import { cn } from "~/lib/utils";
import { useConnectionsStore } from "~/state/connections-store";
import { showConnection, useSettingsStore } from "~/state/settings-store";

export function SettingsHeader() {
  const section = useSettingsStore((state) => state.section);
  const connectionId = useSettingsStore((state) => state.connectionId);
  const connection = useConnectionsStore((state) =>
    state.connections.find((each) => each.id === connectionId),
  );
  const crumbs = settingsCrumbs(section, connection);

  return (
    <header className="flex h-12 shrink-0 items-center gap-3 border-b ps-5 pe-2">
      <nav aria-label="Settings breadcrumb" className="min-w-0">
        <ol className="m-0 flex min-w-0 list-none items-center gap-2 p-0 text-sm sm:gap-3">
          {crumbs.map((crumb, index) => {
            const current = index === crumbs.length - 1;
            return (
              <Fragment key={crumb.label}>
                {index > 0 ? (
                  <li aria-hidden className="text-muted-foreground/60">
                    /
                  </li>
                ) : null}
                <li
                  aria-current={current ? "page" : undefined}
                  className={cn(
                    "flex min-w-0 items-center font-medium",
                    current ? "truncate text-foreground" : "shrink-0 text-muted-foreground",
                  )}
                >
                  {crumb.target === "section" ? (
                    <button
                      type="button"
                      className="cursor-pointer hover:text-foreground"
                      onClick={() => showConnection(null)}
                    >
                      {crumb.label}
                    </button>
                  ) : (
                    <span className="truncate">{crumb.label}</span>
                  )}
                </li>
              </Fragment>
            );
          })}
        </ol>
      </nav>
      <Dialog.Close
        aria-label="Close settings"
        className="ms-auto"
        render={<Button size="icon-sm" variant="ghost" />}
      >
        <XIcon />
      </Dialog.Close>
    </header>
  );
}
