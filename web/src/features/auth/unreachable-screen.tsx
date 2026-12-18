import { ArrowRightIcon, RotateCwIcon } from "lucide-react";

import { MikoLogo } from "~/components/icons/miko-logo";
import { Button } from "~/components/ui/button";
import { Spinner } from "~/components/ui/spinner";
import { useUnreachableScreen } from "~/features/auth/use-unreachable-screen";
import { SettingsGroup } from "~/features/settings/settings-section";

export function UnreachableScreen({ server }: { server: string }) {
  const screen = useUnreachableScreen(server);

  return (
    <div className="fixed inset-0 z-40 overflow-y-auto bg-background text-foreground [-webkit-app-region:no-drag]">
      <main className="mx-auto flex w-full max-w-xl flex-col gap-8 px-4 py-16 sm:px-6">
        <header className="flex flex-col gap-2">
          <MikoLogo className="mb-2 size-10" />
          <h1 className="text-title">Can't reach {screen.host}</h1>
          <p className="text-sm text-muted-foreground">
            miko there isn't answering. It may be turned off, or this computer may be offline. miko
            tries again every few seconds and opens it as soon as it answers.
          </p>
        </header>
        <div className="flex flex-col gap-2">
          <div>
            <Button disabled={screen.retrying} onClick={screen.retry}>
              {screen.retrying ? <Spinner /> : <RotateCwIcon />}
              Try again
            </Button>
          </div>
          {screen.problem ? (
            <p role="alert" className="text-sm text-muted-foreground">
              {screen.problem}
            </p>
          ) : null}
        </div>
        <section className="flex flex-col gap-2">
          <h2 className="text-subheading">Open another workspace</h2>
          <SettingsGroup label="Open another workspace">
            {screen.others.map((row) => (
              <li key={row.target} className="flex min-w-0 items-center gap-3 px-4 py-3">
                <span className="flex min-w-0 flex-1 flex-col">
                  <span className="truncate text-sm font-medium text-foreground">{row.title}</span>
                  <span className="truncate text-xs text-muted-foreground">{row.subtitle}</span>
                </span>
                <Button size="sm" variant="outline" onClick={() => screen.open(row.target)}>
                  Open
                  <ArrowRightIcon />
                </Button>
              </li>
            ))}
          </SettingsGroup>
        </section>
      </main>
    </div>
  );
}
