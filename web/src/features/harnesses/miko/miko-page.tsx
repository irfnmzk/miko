import { PlusIcon } from "lucide-react";
import { Button } from "~/components/ui/button";
import { LoadingState } from "~/components/ui/loading-state";
import { AddEndpointDialog } from "~/features/harnesses/miko/add-endpoint-dialog";
import { HarnessSpendingSection } from "~/features/harnesses/harness-spending-section";
import { EndpointRow } from "~/features/harnesses/miko/endpoint-row";
import { ModelsSection } from "~/features/harnesses/miko/models-section";
import { useModelEndpoints } from "~/features/harnesses/miko/use-model-endpoints";
import { SettingsGroup, SettingsSection } from "~/features/settings/settings-section";
import { showAddEndpoint, useSettingsStore } from "~/state/settings-store";

export function MikoPage() {
  const page = useModelEndpoints();
  const adding = useSettingsStore((state) => state.addingEndpoint);
  const endpoints = page.endpoints;

  return (
    <>
      <SettingsSection
        title="Endpoints"
        action={
          <Button size="sm" variant="outline" onClick={() => showAddEndpoint(true)}>
            <PlusIcon />
            Add
          </Button>
        }
      >
        <p className="text-sm text-muted-foreground">
          miko runs bots itself on any OpenAI-compatible endpoint, such as OpenRouter, Ollama or
          vLLM.
        </p>
        {endpoints === null && !page.error ? <LoadingState label="Loading endpoints" /> : null}
        {endpoints !== null && endpoints.length > 0 ? (
          <SettingsGroup label="Endpoints">
            {endpoints.map((endpoint) => (
              <EndpointRow
                key={endpoint.id}
                endpoint={endpoint}
                busy={page.busyId === endpoint.id}
                onRefresh={() => page.refresh(endpoint.id)}
                onRemove={() => page.remove(endpoint.id)}
              />
            ))}
          </SettingsGroup>
        ) : null}
        {page.error ? (
          <p role="alert" className="text-sm text-destructive-foreground">
            {page.error}
          </p>
        ) : null}
      </SettingsSection>
      {endpoints !== null && endpoints.length > 0 ? <ModelsSection /> : null}
      <HarnessSpendingSection harnessId="miko" unit="usd" />
      <AddEndpointDialog open={adding} onClose={() => showAddEndpoint(false)} />
    </>
  );
}
