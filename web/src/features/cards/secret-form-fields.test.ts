import { describe, expect, it } from "vite-plus/test";

import type { SecretCard } from "~/api/types";
import {
  secretFormFields,
  secretFormInputs,
  secretFormProblem,
} from "~/features/cards/secret-form-fields";

function card(fields: SecretCard["fields"]): SecretCard {
  return {
    botId: "writer",
    action: "save",
    secret: "x-com",
    kind: "",
    secretKind: "login",
    site: "https://x.com",
    fields,
    state: "pending",
  };
}

describe("secure form fields", () => {
  it("labels a login's fields for people and for password managers", () => {
    const fields = secretFormFields(
      card([
        { name: "username", file: false },
        { name: "password", file: false },
      ]),
    );
    expect(fields.map((field) => [field.label, field.input, field.autoComplete])).toEqual([
      ["Username", "text", "username"],
      ["Password", "password", "current-password"],
    ]);
  });

  it("shows an env field by its name and a file field as pasted text", () => {
    const fields = secretFormFields(
      card([
        { name: "GH_TOKEN", file: false },
        { name: "GOOGLE_APPLICATION_CREDENTIALS", file: true },
      ]),
    );
    expect(fields.map((field) => [field.label, field.input])).toEqual([
      ["GH_TOKEN", "password"],
      ["GOOGLE_APPLICATION_CREDENTIALS", "file"],
    ]);
  });

  it("needs every value except the authenticator key", () => {
    const fields = secretFormFields(
      card([
        { name: "username", file: false },
        { name: "password", file: false },
        { name: "totp", file: false },
      ]),
    );
    expect(secretFormProblem(fields, { username: "ada" })).toBe("Password needs a value.");
    expect(secretFormProblem(fields, { username: "ada", password: "hunter22" })).toBeNull();
  });

  it("sends each field with its value and the file flag", () => {
    const fields = secretFormFields(card([{ name: "KEY_FILE", file: true }]));
    expect(secretFormInputs(fields, { KEY_FILE: "{}" })).toEqual([
      { name: "KEY_FILE", file: true, value: "{}", keep: false },
    ]);
  });
});
