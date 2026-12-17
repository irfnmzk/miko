import { KeyRoundIcon, RefreshCwIcon } from "lucide-react";

import { Button } from "~/components/ui/button";
import { AddAccountDialog } from "~/features/harnesses/kiro/add-account-dialog";
import { SettingsSection } from "~/features/settings/settings-section";
import { CommandBox } from "~/features/setup/command-box";
import { SetupStep } from "~/features/setup/setup-step";
import { signInText } from "~/features/setup/setup-text";
import { useSetupActions } from "~/features/setup/use-setup-actions";
import { useSetupStatus } from "~/features/setup/use-setup-status";
import { isAgentReady } from "~/state/setup-store";

export function KiroSetupSection() {
  const setup = useSetupStatus();
  const actions = useSetupActions();
  if (setup === null || isAgentReady(setup)) return null;
  const agent = setup.agent;

  return (
    <SettingsSection
      title={`Set up ${agent.name}`}
      action={
        <Button
          size="sm"
          variant="outline"
          disabled={actions.checking}
          onClick={actions.checkAgain}
        >
          <RefreshCwIcon />
          Check again
        </Button>
      }
    >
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
          {agent.installed && !agent.signedIn ? (
            <div>
              <Button type="button" variant="outline" size="sm" onClick={actions.openKeyDialog}>
                <KeyRoundIcon />
                Use a {agent.name} API key instead
              </Button>
            </div>
          ) : null}
        </SetupStep>
      </ol>
      {actions.error ? (
        <p role="alert" className="text-sm text-destructive-foreground">
          {actions.error}
        </p>
      ) : null}
      <AddAccountDialog
        agent={agent.name}
        open={actions.addingKey}
        onClose={actions.closeKeyDialog}
        onAdded={actions.keyAdded}
      />
    </SettingsSection>
  );
}
