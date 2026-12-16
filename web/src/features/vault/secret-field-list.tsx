import { LogInIcon, PlusIcon } from "lucide-react";

import { Button } from "~/components/ui/button";
import { SecretFieldRowView } from "~/features/vault/secret-field-row";
import type { SecretFieldRows } from "~/features/vault/use-secret-field-rows";

export function SecretFieldList({
  fields,
  showLogin,
}: {
  fields: SecretFieldRows;
  showLogin: boolean;
}) {
  return (
    <div className="flex min-w-0 flex-col gap-3">
      {fields.rows.length > 0 ? (
        <ul aria-label="Fields" className="flex min-w-0 flex-col gap-3">
          {fields.rows.map((row) => (
            <SecretFieldRowView
              key={row.key}
              row={row}
              onChange={(change) => fields.change(row.key, change)}
              onRemove={() => fields.remove(row.key)}
            />
          ))}
        </ul>
      ) : null}
      <div className="flex flex-wrap items-center gap-1.5">
        <Button
          type="button"
          size="xs"
          variant="outline"
          disabled={!fields.canAdd}
          onClick={fields.add}
        >
          <PlusIcon />
          Add field
        </Button>
        {showLogin ? (
          <Button type="button" size="xs" variant="outline" onClick={fields.addLogin}>
            <LogInIcon />
            Login preset
          </Button>
        ) : null}
      </div>
    </div>
  );
}
