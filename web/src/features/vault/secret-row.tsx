import { KeyRoundIcon } from "lucide-react";

import type { Secret } from "~/api/types";
import { SecretRowMenu } from "~/features/vault/secret-row-menu";
import { fieldsText } from "~/features/vault/vault-text";
import { showDeleteSecret, showEditSecret } from "~/state/vault-dialogs-store";

export function SecretRow({ secret, lastUsed }: { secret: Secret; lastUsed: string }) {
  return (
    <li className="flex min-w-0 items-center gap-3 px-4 py-3">
      <KeyRoundIcon aria-hidden className="size-5 shrink-0 text-muted-foreground" />
      <span className="flex min-w-0 flex-1 flex-col">
        <span className="truncate text-sm font-medium text-foreground">{secret.name}</span>
        {secret.site ? (
          <span className="truncate text-xs text-muted-foreground">{secret.site}</span>
        ) : null}
        <span className="font-mono text-xs text-muted-foreground [overflow-wrap:anywhere] sm:truncate">
          {fieldsText(secret.fields)}
        </span>
        <span className="mt-0.5 text-xs text-muted-foreground sm:hidden">{lastUsed}</span>
      </span>
      <span className="shrink-0 text-xs text-muted-foreground max-sm:hidden">{lastUsed}</span>
      <SecretRowMenu
        name={secret.name}
        onEdit={() => showEditSecret(secret)}
        onDelete={() => showDeleteSecret(secret)}
      />
    </li>
  );
}
