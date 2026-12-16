import { DeleteSecretDialog } from "~/features/vault/delete-secret-dialog";
import { SecretDialog } from "~/features/vault/secret-dialog";
import { SecretList } from "~/features/vault/secret-list";
import { VaultActivity } from "~/features/vault/vault-activity";
import { VaultBots } from "~/features/vault/vault-bots";

export function VaultPage() {
  return (
    <>
      <SecretList />
      <VaultBots />
      <VaultActivity />
      <SecretDialog />
      <DeleteSecretDialog />
    </>
  );
}
