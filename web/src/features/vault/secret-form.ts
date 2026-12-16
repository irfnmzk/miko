import type { SecretField, SecretFieldInput } from "~/api/types";
import {
  SecretFieldPassword,
  SecretFieldSite,
  SecretFieldTOTP,
  SecretFieldUser,
} from "~/api/types";

export interface SecretFieldRow {
  key: number;
  name: string;
  file: boolean;
  value: string;
  stored: boolean;
  fixedName: boolean;
}

export type ValueInputKind = "file" | "text" | "hidden";

const maxFields = 20;
const maxValueBytes = 64 * 1024;
const secretNamePattern = /^[a-z0-9]+(-[a-z0-9]+)*$/;
const envNamePattern = /^[A-Z_][A-Z0-9_]*$/;
const reservedFields = [SecretFieldSite, SecretFieldUser, SecretFieldPassword, SecretFieldTOTP];

export function isReservedField(name: string): boolean {
  return reservedFields.includes(name);
}

export function valueInputKind(row: SecretFieldRow): ValueInputKind {
  if (row.file) return "file";
  if (row.name === SecretFieldSite || row.name === SecretFieldUser) return "text";
  return "hidden";
}

function nextKey(rows: readonly SecretFieldRow[]): number {
  return rows.reduce((highest, row) => Math.max(highest, row.key), 0) + 1;
}

export function addedRow(rows: readonly SecretFieldRow[], name = ""): SecretFieldRow {
  return { key: nextKey(rows), name, file: false, value: "", stored: false, fixedName: false };
}

export function storedRows(fields: readonly SecretField[]): SecretFieldRow[] {
  return fields.map((field, index) => ({
    key: index + 1,
    name: field.name,
    file: field.file,
    value: "",
    stored: true,
    fixedName: true,
  }));
}

export function requestedRows(fields: readonly SecretField[]): SecretFieldRow[] {
  return fields.map((field, index) => ({
    key: index + 1,
    name: field.name,
    file: field.file,
    value: "",
    stored: false,
    fixedName: true,
  }));
}

export function withLoginRows(rows: readonly SecretFieldRow[]): SecretFieldRow[] {
  const kept = rows.filter((row) => row.stored || row.name !== "" || row.value !== "");
  const result = [...kept];
  for (const name of reservedFields) {
    if (result.some((row) => row.name === name)) continue;
    result.push(addedRow(result, name));
  }
  return result;
}

export function clearedValues(rows: readonly SecretFieldRow[]): SecretFieldRow[] {
  return rows.map((row) => ({ ...row, value: "" }));
}

export function fieldInputs(rows: readonly SecretFieldRow[]): SecretFieldInput[] {
  return rows.map((row) => {
    const keep = row.stored && row.value === "";
    return { name: row.name, file: row.file, value: keep ? "" : row.value, keep };
  });
}

export function secretNameProblem(name: string): string | null {
  if (name.length > 64 || !secretNamePattern.test(name)) {
    return "Use lowercase letters, digits and dashes, like x-com or aws-prod.";
  }
  return null;
}

export function fieldNameProblem(row: SecretFieldRow): string | null {
  if (isReservedField(row.name)) {
    return row.file ? `${row.name} can't be a file.` : null;
  }
  if (!envNamePattern.test(row.name)) {
    return "Use an env var name like GH_TOKEN, or site, username, password, totp.";
  }
  return null;
}

function valueBytes(value: string): number {
  return new TextEncoder().encode(value).length;
}

function rowProblem(row: SecretFieldRow): string | null {
  const nameProblem = fieldNameProblem(row);
  if (nameProblem !== null) return nameProblem;
  if (!row.stored && row.value === "") return `${row.name} needs a value.`;
  if (valueBytes(row.value) > maxValueBytes) return `${row.name} is longer than 64 KB.`;
  return null;
}

function duplicateName(rows: readonly SecretFieldRow[]): string | null {
  const seen = new Set<string>();
  for (const row of rows) {
    if (seen.has(row.name)) return row.name;
    seen.add(row.name);
  }
  return null;
}

export function fieldsProblem(rows: readonly SecretFieldRow[]): string | null {
  if (rows.length === 0) return "Add at least one field.";
  if (rows.length > maxFields) return `A secret holds at most ${maxFields} fields.`;
  const duplicate = duplicateName(rows);
  if (duplicate !== null) return `${duplicate} is there twice.`;
  for (const row of rows) {
    const problem = rowProblem(row);
    if (problem !== null) return problem;
  }
  return null;
}

export function canAddField(rows: readonly SecretFieldRow[]): boolean {
  return rows.length < maxFields;
}
