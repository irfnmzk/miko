import { FileTextIcon, XIcon } from "lucide-react";

import { Button } from "~/components/ui/button";
import { InputGroup, InputGroupInput } from "~/components/ui/input-group";
import { Toggle } from "~/components/ui/toggle";
import { isReservedField, type SecretFieldRow } from "~/features/vault/secret-form";
import { SecretValueInput } from "~/features/vault/secret-value-input";
import type { RowChange } from "~/features/vault/use-secret-field-rows";

export function SecretFieldRowView({
  row,
  onChange,
  onRemove,
}: {
  row: SecretFieldRow;
  onChange: (change: RowChange) => void;
  onRemove: () => void;
}) {
  const fileLocked = row.fixedName || isReservedField(row.name);
  const fieldName = row.name === "" ? "this field" : row.name;

  return (
    <li className="flex min-w-0 flex-col gap-1.5">
      <div className="flex min-w-0 items-center gap-1.5">
        {row.fixedName ? (
          <span className="min-w-0 flex-1 truncate font-mono text-xs text-foreground">
            {row.name}
          </span>
        ) : (
          <InputGroup className="flex-1">
            <InputGroupInput
              aria-label="Field name"
              placeholder="GH_TOKEN"
              value={row.name}
              autoCapitalize="off"
              autoCorrect="off"
              spellCheck={false}
              className="font-mono"
              onChange={(event) => onChange({ name: event.currentTarget.value })}
            />
          </InputGroup>
        )}
        <Toggle
          size="sm"
          variant="outline"
          aria-label={`${fieldName} is a file`}
          pressed={row.file}
          disabled={fileLocked}
          onPressedChange={(file) => onChange({ file })}
        >
          <FileTextIcon />
        </Toggle>
        <Button
          type="button"
          size="icon-xs"
          variant="ghost-muted"
          aria-label={`Remove ${fieldName}`}
          onClick={onRemove}
        >
          <XIcon />
        </Button>
      </div>
      <SecretValueInput row={row} onChange={(value) => onChange({ value })} />
    </li>
  );
}
