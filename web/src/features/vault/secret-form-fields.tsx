import { InputGroup, InputGroupInput } from "~/components/ui/input-group";
import { SecretFieldList } from "~/features/vault/secret-field-list";
import type { useSecretDialog } from "~/features/vault/use-secret-dialog";

export function SecretFormFields({ dialog }: { dialog: ReturnType<typeof useSecretDialog> }) {
  return (
    <div className="flex flex-col gap-4">
      <label className="flex flex-col gap-1.5">
        <span className="text-xs font-medium text-muted-foreground">Name</span>
        <InputGroup>
          <InputGroupInput
            autoFocus={!dialog.editing}
            readOnly={dialog.editing}
            value={dialog.name}
            placeholder="github"
            spellCheck={false}
            autoCapitalize="off"
            autoCorrect="off"
            onChange={(event) => dialog.setName(event.currentTarget.value)}
          />
        </InputGroup>
        <span className="text-xs text-muted-foreground">
          Bots ask for a secret by this name. Lowercase letters, digits and dashes.
        </span>
      </label>
      <div className="flex flex-col gap-1.5">
        <span className="text-xs font-medium text-muted-foreground">Fields</span>
        <SecretFieldList fields={dialog.fields} showLogin />
        <span className="text-xs text-muted-foreground">
          Fields named like GH_TOKEN become env vars; file fields become files. A login uses site,
          username, password and totp.
        </span>
      </div>
      {dialog.error ? (
        <p role="alert" className="text-sm text-destructive-foreground">
          {dialog.error}
        </p>
      ) : null}
    </div>
  );
}
