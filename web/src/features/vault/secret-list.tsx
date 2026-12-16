import { KeyRoundIcon, PlusIcon } from "lucide-react";

import { Button } from "~/components/ui/button";
import { Empty } from "~/components/ui/empty";
import { EmptyDescription } from "~/components/ui/empty-description";
import { EmptyMedia } from "~/components/ui/empty-media";
import { EmptyTitle } from "~/components/ui/empty-title";
import { useBotNames } from "~/features/connections/use-bot-names";
import { SettingsGroup, SettingsSection } from "~/features/settings/settings-section";
import { SecretRow } from "~/features/vault/secret-row";
import { lastUsedText } from "~/features/vault/vault-text";
import { useNow } from "~/lib/use-now";
import { showAddSecret } from "~/state/vault-dialogs-store";
import { useVaultStore } from "~/state/vault-store";

function AddButton() {
  return (
    <Button size="sm" variant="outline" onClick={() => showAddSecret(true)}>
      <PlusIcon />
      Add
    </Button>
  );
}

export function SecretList() {
  const secrets = useVaultStore((state) => state.vault.secrets);
  const names = useBotNames();
  const now = useNow(60_000);

  if (secrets.length === 0) {
    return (
      <Empty size="compact">
        <EmptyMedia variant="icon">
          <KeyRoundIcon />
        </EmptyMedia>
        <EmptyTitle>No secrets yet</EmptyTitle>
        <EmptyDescription>
          Logins, tokens and keys your bots use. Bots can also ask you for one in chat.
        </EmptyDescription>
        <AddButton />
      </Empty>
    );
  }

  return (
    <SettingsSection title="Secrets" action={<AddButton />}>
      <SettingsGroup label="Secrets">
        {secrets.map((secret) => (
          <SecretRow key={secret.id} secret={secret} lastUsed={lastUsedText(secret, names, now)} />
        ))}
      </SettingsGroup>
    </SettingsSection>
  );
}
