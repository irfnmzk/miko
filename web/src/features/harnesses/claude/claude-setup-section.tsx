import { RefreshCwIcon } from "lucide-react";

import type { ClaudeStatus } from "~/api/types";
import { Button } from "~/components/ui/button";
import { SettingsSection } from "~/features/settings/settings-section";
import { CommandBox } from "~/features/setup/command-box";
import { SetupStep } from "~/features/setup/setup-step";

export function ClaudeSetupSection({
  status,
  checking,
  onCheckAgain,
}: {
  status: ClaudeStatus;
  checking: boolean;
  onCheckAgain: () => void;
}) {
  return (
    <SettingsSection
      title="Set up Claude Code"
      action={
        <Button size="sm" variant="outline" disabled={checking} onClick={onCheckAgain}>
          <RefreshCwIcon />
          Check again
        </Button>
      }
    >
      <p className="text-sm text-muted-foreground">
        Bots use your own Claude Code, signed in with your Claude plan, on the machine that runs
        miko.
      </p>
      <ol className="flex flex-col gap-6">
        <SetupStep done={status.installed} title="Install Claude Code">
          {status.installed ? null : (
            <>
              <p className="text-sm text-muted-foreground">Run this in a terminal:</p>
              <CommandBox command={status.installCommand} label="Copy install command" />
            </>
          )}
        </SetupStep>
        <SetupStep done={status.signedIn} title="Sign in to Claude Code">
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
