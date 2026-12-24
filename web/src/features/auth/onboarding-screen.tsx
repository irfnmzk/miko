import { ArrowLeftIcon } from "lucide-react";

import type { Me } from "~/api/types";
import { MikoLogo } from "~/components/icons/miko-logo";
import { Button } from "~/components/ui/button";
import { InputGroup, InputGroupInput } from "~/components/ui/input-group";
import { Spinner } from "~/components/ui/spinner";
import { canGoBackFromOnboarding } from "~/features/auth/onboarding-text";
import { sendWindowAction } from "~/features/desktop/desktop-bridge";
import { useOnboardingForm } from "~/features/auth/use-onboarding-form";
import { useVisualViewport } from "~/lib/use-visual-viewport";
import { useDeviceStore } from "~/state/device-store";

export function OnboardingScreen({ me }: { me: Me }) {
  const form = useOnboardingForm(me);
  const device = useDeviceStore((store) => store.device);
  useVisualViewport();

  return (
    <div className="fixed inset-0 max-md:bottom-auto max-md:h-[var(--visual-viewport-height,100dvh)] z-40 overflow-y-auto bg-background text-foreground [-webkit-app-region:no-drag]">
      <main className="mx-auto flex w-full max-w-xl flex-col gap-8 px-4 py-16 sm:px-6">
        <header className="flex flex-col gap-2">
          <MikoLogo className="mb-2 size-10" />
          <h1 className="text-title">Welcome to miko</h1>
          <p className="text-sm text-muted-foreground">
            {me.workspaceName === ""
              ? "Tell miko what to call you."
              : `Tell ${me.workspaceName} what to call you.`}
          </p>
        </header>
        <form className="flex flex-col gap-3" onSubmit={form.submit}>
          <label className="flex min-w-0 flex-col gap-1.5">
            <span className="text-label text-muted-foreground">Your name</span>
            <InputGroup>
              <InputGroupInput
                autoFocus
                required
                maxLength={40}
                value={form.name}
                autoComplete="name"
                onChange={(event) => form.setName(event.currentTarget.value)}
              />
            </InputGroup>
          </label>
          {form.askWorkspace ? (
            <label className="flex min-w-0 flex-col gap-1.5">
              <span className="text-label text-muted-foreground">Workspace name</span>
              <InputGroup>
                <InputGroupInput
                  required
                  maxLength={40}
                  value={form.workspaceName}
                  placeholder={form.workspacePlaceholder}
                  autoComplete="off"
                  onChange={(event) => form.setWorkspaceName(event.currentTarget.value)}
                />
              </InputGroup>
            </label>
          ) : null}
          <div className="flex gap-2">
            {canGoBackFromOnboarding(device) ? (
              <Button
                type="button"
                variant="outline"
                disabled={form.saving}
                onClick={() => sendWindowAction("leave-server")}
              >
                <ArrowLeftIcon />
                Back
              </Button>
            ) : null}
            <Button type="submit" disabled={form.saving || !form.complete}>
              {form.saving ? <Spinner /> : null}
              Continue
            </Button>
          </div>
          {form.problem ? (
            <p role="alert" className="text-sm text-destructive-foreground">
              {form.problem}
            </p>
          ) : null}
        </form>
      </main>
    </div>
  );
}
