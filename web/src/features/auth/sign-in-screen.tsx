import { MonitorIcon } from "lucide-react";

import { MikoLogo } from "~/components/icons/miko-logo";
import { Button } from "~/components/ui/button";
import { InputGroup, InputGroupInput } from "~/components/ui/input-group";
import { Spinner } from "~/components/ui/spinner";
import { AddWorkspaceScreen } from "~/features/auth/add-workspace-screen";
import { LeaveServerSection } from "~/features/auth/leave-server-section";
import { PairingHelp } from "~/features/auth/pairing-help";
import { SavedServersSection } from "~/features/auth/saved-servers-section";
import { useSignInForm } from "~/features/auth/use-sign-in-form";
import { useVisualViewport } from "~/lib/use-visual-viewport";

export function SignInScreen() {
  const form = useSignInForm();
  useVisualViewport();

  if (form.adding) {
    return (
      <div className="fixed inset-0 max-md:bottom-auto max-md:h-[var(--visual-viewport-height,100dvh)] z-40 overflow-y-auto bg-background text-foreground [-webkit-app-region:no-drag]">
        <AddWorkspaceScreen
          link={form.link}
          setLink={form.setLink}
          signingIn={form.signingIn}
          problem={form.problem}
          submit={form.submit}
          back={form.back}
        />
      </div>
    );
  }

  return (
    <div className="fixed inset-0 max-md:bottom-auto max-md:h-[var(--visual-viewport-height,100dvh)] z-40 overflow-y-auto bg-background text-foreground [-webkit-app-region:no-drag]">
      <main className="mx-auto flex w-full max-w-xl flex-col gap-8 px-4 py-16 sm:px-6">
        <header className="flex flex-col gap-2">
          <MikoLogo className="mb-2 size-10" />
          <h1 className="text-title">{form.desktopSetup ? "Set up miko" : "Sign in to miko"}</h1>
          <PairingHelp desktopSetup={form.desktopSetup} />
        </header>
        {form.desktopSetup ? <SavedServersSection /> : null}
        {form.desktopSetup ? (
          <section className="flex flex-col gap-2">
            <h2 className="text-subheading">Run on this computer</h2>
            <p className="text-sm text-muted-foreground">
              Bots, chats and their computer live here. miko stops when you quit the app.
            </p>
            <div>
              <Button
                type="button"
                variant="outline"
                disabled={form.signingIn}
                onClick={form.runHere}
              >
                <MonitorIcon />
                Run on this computer
              </Button>
            </div>
          </section>
        ) : null}
        <form className="flex flex-col gap-3" onSubmit={form.submit}>
          {form.desktopSetup ? <h2 className="text-subheading">Connect to a server</h2> : null}
          <label className="flex min-w-0 flex-col gap-1.5">
            <span className="text-label text-muted-foreground">Pairing link</span>
            <InputGroup>
              <InputGroupInput
                autoFocus={!form.desktopSetup}
                value={form.link}
                placeholder="https://…/pair#code=…"
                spellCheck={false}
                autoCapitalize="off"
                autoComplete="off"
                onChange={(event) => form.setLink(event.currentTarget.value)}
              />
            </InputGroup>
          </label>
          <div>
            <Button type="submit" disabled={form.signingIn || form.link.trim() === ""}>
              {form.signingIn ? <Spinner /> : null}
              {form.desktopSetup ? "Connect" : "Sign in"}
            </Button>
          </div>
          {form.problem ? (
            <p role="alert" className="text-sm text-destructive-foreground">
              {form.problem}
            </p>
          ) : null}
        </form>
        <LeaveServerSection />
      </main>
    </div>
  );
}
