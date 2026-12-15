import { SetupScreen } from "~/features/setup/setup-screen";
import { useSetupStatus } from "~/features/setup/use-setup-status";
import { isAgentReady } from "~/state/setup-store";

export function SetupGate() {
  const setup = useSetupStatus();
  if (setup === null || isAgentReady(setup)) return null;
  return <SetupScreen setup={setup} />;
}
