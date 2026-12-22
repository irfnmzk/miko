import { CLIHarnessPage } from "~/features/harnesses/cli/cli-harness-page";
import { cliHarnessOf } from "~/features/harnesses/cli/cli-harnesses";
import { HarnessRow } from "~/features/harnesses/harness-row";
import { KiroPage } from "~/features/harnesses/kiro/kiro-page";
import { MikoPage } from "~/features/harnesses/miko/miko-page";
import { useHarnessCatalogs } from "~/features/composer/use-harness-catalogs";
import { SettingsGroup, SettingsSection } from "~/features/settings/settings-section";
import { showHarness, useSettingsStore } from "~/state/settings-store";

export function HarnessesPage() {
  const harnessId = useSettingsStore((state) => state.harnessId);
  const catalogs = useHarnessCatalogs();
  if (harnessId === "kiro") return <KiroPage />;
  if (harnessId === "miko") return <MikoPage />;
  const cliHarness = cliHarnessOf(harnessId ?? "");
  if (cliHarness) return <CLIHarnessPage key={cliHarness.id} harness={cliHarness} />;
  return (
    <SettingsSection title="Harnesses">
      <p className="text-sm text-muted-foreground">
        A harness runs your bots on a model. Each chat stays on the harness it started with.
      </p>
      <SettingsGroup label="Harnesses">
        {catalogs.map((catalog) => (
          <HarnessRow key={catalog.id} catalog={catalog} onOpen={() => showHarness(catalog.id)} />
        ))}
      </SettingsGroup>
    </SettingsSection>
  );
}
