import { CheckIcon, CopyIcon, HouseIcon, RotateCwIcon, XIcon } from "lucide-react";

import { MikoLogo } from "~/components/icons/miko-logo";
import { Button } from "~/components/ui/button";
import { type CopyState, useCrashScreen } from "~/features/crash/use-crash-screen";

export function CrashScreen({ error }: { error: unknown }) {
  const screen = useCrashScreen(error);

  return (
    <div className="fixed inset-0 z-50 overflow-y-auto bg-background text-foreground [-webkit-app-region:no-drag]">
      <main className="mx-auto flex w-full max-w-xl flex-col gap-6 px-4 py-16 sm:px-6">
        <header className="flex flex-col gap-2">
          <MikoLogo className="mb-2 size-10" />
          <h1 className="text-title">Something went wrong</h1>
          <p role="alert" className="text-sm break-words text-muted-foreground">
            {screen.message}
          </p>
        </header>
        <div className="flex flex-wrap gap-2">
          <Button size="sm" onClick={screen.reload}>
            <RotateCwIcon />
            Reload app
          </Button>
          <Button size="sm" variant="outline" onClick={screen.copy}>
            <CopyStateIcon state={screen.copyState} />
            {copyLabel(screen.copyState)}
          </Button>
          <Button size="sm" variant="outline" onClick={screen.goHome}>
            <HouseIcon />
            Go home
          </Button>
        </div>
        <section className="overflow-hidden rounded-lg border border-border">
          <h2 className="px-3 py-1.5 text-xs font-medium text-muted-foreground">Error report</h2>
          <pre className="max-h-96 overflow-auto border-t border-border px-3 py-2 text-xs whitespace-pre-wrap break-words">
            {screen.report}
          </pre>
        </section>
      </main>
    </div>
  );
}

function CopyStateIcon({ state }: { state: CopyState }) {
  if (state === "copied") return <CheckIcon />;
  if (state === "failed") return <XIcon />;
  return <CopyIcon />;
}

function copyLabel(state: CopyState): string {
  if (state === "copied") return "Copied";
  if (state === "failed") return "Couldn't copy";
  return "Copy error";
}
