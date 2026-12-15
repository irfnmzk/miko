import { RefreshCwIcon, ServerIcon } from "lucide-react";

import type { Setup } from "~/api/types";
import { Button } from "~/components/ui/button";
import { CommandBox } from "~/features/setup/command-box";
import { SetupStep } from "~/features/setup/setup-step";
import { computerAdvice, computerButtonLabel, signInText } from "~/features/setup/setup-text";
import { useSetupActions } from "~/features/setup/use-setup-actions";

export function SetupScreen({ setup }: { setup: Setup }) {
  const actions = useSetupActions();
  const agent = setup.agent;

  return (
    <div className="fixed inset-0 z-40 overflow-y-auto bg-background text-foreground [-webkit-app-region:no-drag]">
      <main className="mx-auto flex w-full max-w-xl flex-col gap-8 px-4 py-16 sm:px-6">
        <header className="flex flex-col gap-2">
          <h1 className="text-xl font-semibold">Set up miko</h1>
          <p className="text-sm text-muted-foreground">
            miko runs your bots on {agent.name}. This page checks again by itself as you go.
          </p>
        </header>
        <ol className="flex flex-col gap-6">
          <SetupStep done={agent.installed} title={`Install ${agent.name} CLI`}>
            {agent.installed ? null : (
              <>
                <p className="text-sm text-muted-foreground">Run this in a terminal:</p>
                <CommandBox command={agent.installCommand} label="Copy install command" />
              </>
            )}
          </SetupStep>
          <SetupStep done={agent.signedIn} title={`Sign in to ${agent.name}`}>
            <p className="text-sm text-muted-foreground">{signInText(setup)}</p>
            {agent.installed && !agent.signedIn ? (
              <CommandBox command={agent.signInCommand} label="Copy sign-in command" />
            ) : null}
          </SetupStep>
          <SetupStep done={setup.computer.ready} title="Bots' computer (optional)">
            <p className="text-sm text-muted-foreground">{computerAdvice(setup)}</p>
            {setup.computer.ready ? null : (
              <div>
                <Button type="button" size="sm" variant="outline" onClick={actions.addComputer}>
                  <ServerIcon />
                  {computerButtonLabel(setup)}
                </Button>
              </div>
            )}
          </SetupStep>
        </ol>
        <div className="flex items-center gap-3">
          <Button
            type="button"
            variant="outline"
            disabled={actions.checking}
            onClick={actions.checkAgain}
          >
            <RefreshCwIcon />
            Check again
          </Button>
          {actions.error ? (
            <p role="alert" className="text-sm text-destructive-foreground">
              {actions.error}
            </p>
          ) : null}
        </div>
      </main>
    </div>
  );
}
