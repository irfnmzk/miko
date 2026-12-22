import { RefreshCwIcon } from "lucide-react";

import type { CLIStatus } from "~/api/types";
import { Button } from "~/components/ui/button";
import type { CLIHarness } from "~/features/harnesses/cli/cli-harnesses";
import { SettingsSection } from "~/features/settings/settings-section";
import { CommandBox } from "~/features/setup/command-box";
import { SetupStep } from "~/features/setup/setup-step";

export function CLISetupSection({
  harness,
  status,
  checking,
  onCheckAgain,
}: {
  harness: CLIHarness;
  status: CLIStatus;
  checking: boolean;
  onCheckAgain: () => void;
}) {
  return (
    <SettingsSection
      title={`Set up ${harness.name}`}
      action={
        <Button size="sm" variant="outline" disabled={checking} onClick={onCheckAgain}>
          <RefreshCwIcon />
          Check again
        </Button>
      }
    >
      <p className="text-sm text-muted-foreground">
        Bots use your own {harness.name}, signed in with {harness.signsInWith}, on the machine that
        runs miko.
      </p>
      <ol className="flex flex-col gap-6">
        <SetupStep done={status.installed} title={`Install ${harness.name}`}>
          {status.installed ? null : (
            <>
              <p className="text-sm text-muted-foreground">Run this in a terminal:</p>
              <CommandBox command={status.installCommand} label="Copy install command" />
            </>
          )}
        </SetupStep>
        <SetupStep done={status.signedIn} title={`Sign in to ${harness.name}`}>
          {status.installed && !status.signedIn ? (
            <>
              <p className="text-sm text-muted-foreground">Run this in a terminal:</p>
              <CommandBox command={status.signInCommand} label="Copy sign-in command" />
            </>
          ) : null}
        </SetupStep>
      </ol>
    </SettingsSection>
  );
}
