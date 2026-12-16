import { useState } from "react";

import {
  addedRow,
  canAddField,
  clearedValues,
  type SecretFieldRow,
  withLoginRows,
} from "~/features/vault/secret-form";

export type RowChange = Partial<Pick<SecretFieldRow, "name" | "file" | "value">>;

export function useSecretFieldRows(initialRows: () => SecretFieldRow[]) {
  const [rows, setRows] = useState<SecretFieldRow[]>(initialRows);

  return {
    rows,
    canAdd: canAddField(rows),
    add: () => setRows((current) => [...current, addedRow(current)]),
    addLogin: () => setRows(withLoginRows),
    remove: (key: number) => setRows((current) => current.filter((row) => row.key !== key)),
    change: (key: number, change: RowChange) =>
      setRows((current) => current.map((row) => (row.key === key ? { ...row, ...change } : row))),
    clearValues: () => setRows(clearedValues),
  };
}

export type SecretFieldRows = ReturnType<typeof useSecretFieldRows>;
