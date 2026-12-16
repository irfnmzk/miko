import { LoadingState } from "~/components/ui/loading-state";
import { SetupScreen } from "~/features/setup/setup-screen";
import { useSetupStatus } from "~/features/setup/use-setup-status";
import { isAgentReady } from "~/state/setup-store";

export function SetupGate() {
  const setup = useSetupStatus();
  if (setup === null) {
    return (
      <div className="fixed inset-0 z-40 flex bg-background">
        <LoadingState label="Checking setup" />
      </div>
    );
  }
  if (isAgentReady(setup)) return null;
  return <SetupScreen setup={setup} />;
}
