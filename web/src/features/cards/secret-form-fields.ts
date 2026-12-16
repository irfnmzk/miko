import type { SecretCard, SecretFieldInput } from "~/api/types";
import { SecretFieldPassword, SecretFieldTOTP, SecretFieldUser } from "~/api/types";

export type SecretFormInput = "text" | "password" | "file";

export interface SecretFormField {
  name: string;
  label: string;
  input: SecretFormInput;
  autoComplete: string;
  optional: boolean;
}

const maxValueBytes = 64 * 1024;

const loginFields: Record<string, Omit<SecretFormField, "name">> = {
  [SecretFieldUser]: {
    label: "Username",
    input: "text",
    autoComplete: "username",
    optional: false,
  },
  [SecretFieldPassword]: {
    label: "Password",
    input: "password",
    autoComplete: "current-password",
    optional: false,
  },
  [SecretFieldTOTP]: {
    label: "Authenticator key",
    input: "password",
    autoComplete: "off",
    optional: true,
  },
};

export function secretFormFields(card: SecretCard): SecretFormField[] {
  return card.fields.map((field) => {
    const login = loginFields[field.name];
    if (login !== undefined) return { name: field.name, ...login };
    return {
      name: field.name,
      label: field.name,
      input: field.file ? "file" : "password",
      autoComplete: "off",
      optional: false,
    };
  });
}

export function secretFormProblem(
  fields: readonly SecretFormField[],
  values: Readonly<Record<string, string>>,
): string | null {
  for (const field of fields) {
    const value = values[field.name] ?? "";
    if (value === "" && !field.optional) return `${field.label} needs a value.`;
    if (new TextEncoder().encode(value).length > maxValueBytes) {
      return `${field.label} is longer than 64 KB.`;
    }
  }
  return null;
}

export function secretFormInputs(
  fields: readonly SecretFormField[],
  values: Readonly<Record<string, string>>,
): SecretFieldInput[] {
  return fields.map((field) => ({
    name: field.name,
    file: field.input === "file",
    value: values[field.name] ?? "",
    keep: false,
  }));
}
