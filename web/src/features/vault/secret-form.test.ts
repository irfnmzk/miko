import { describe, expect, it } from "vite-plus/test";

import {
  addedRow,
  fieldInputs,
  fieldsProblem,
  requestedRows,
  secretNameProblem,
  storedRows,
  valueInputKind,
  withLoginRows,
} from "~/features/vault/secret-form";

describe("secret form", () => {
  it("keeps a stored field whose value is left empty", () => {
    const [token] = storedRows([{ name: "GH_TOKEN", file: false }]);
    const key = { key: 2, name: "SSH_KEY", file: true, value: "new key", stored: true };
    const rows = [token ?? addedRow([]), { ...key, fixedName: true }];
    expect(fieldInputs(rows)).toEqual([
      { name: "GH_TOKEN", file: false, value: "", keep: true },
      { name: "SSH_KEY", file: true, value: "new key", keep: false },
    ]);
  });

  it("sends a new field with its value and without keep", () => {
    const row = { ...addedRow([], "API_KEY"), value: "abc" };
    expect(fieldInputs([row])).toEqual([
      { name: "API_KEY", file: false, value: "abc", keep: false },
    ]);
  });

  it("needs a value for every new field but not for stored ones", () => {
    expect(fieldsProblem(storedRows([{ name: "GH_TOKEN", file: false }]))).toBeNull();
    expect(fieldsProblem([addedRow([], "GH_TOKEN")])).toBe("GH_TOKEN needs a value.");
    expect(fieldsProblem(requestedRows([{ name: "password", file: false }]))).toBe(
      "password needs a value.",
    );
  });

  it("refuses field names that are neither env vars nor login fields", () => {
    const row = { ...addedRow([], "gh-token"), value: "x" };
    expect(fieldsProblem([row])).toMatch(/env var name/);
    expect(fieldsProblem([{ ...row, name: "password", file: true }])).toBe(
      "password can't be a file.",
    );
  });

  it("refuses the same field twice", () => {
    const first = { ...addedRow([], "TOKEN"), value: "a" };
    const second = { ...addedRow([first], "TOKEN"), value: "b" };
    expect(fieldsProblem([first, second])).toBe("TOKEN is there twice.");
  });

  it("checks secret names like the server", () => {
    expect(secretNameProblem("aws-prod")).toBeNull();
    expect(secretNameProblem("AWS")).not.toBeNull();
    expect(secretNameProblem("aws--prod")).not.toBeNull();
  });

  it("fills the login fields once and drops an empty row", () => {
    const rows = withLoginRows([addedRow([])]);
    expect(rows.map((row) => row.name)).toEqual(["site", "username", "password", "totp"]);
    expect(withLoginRows(rows).length).toBe(4);
  });

  it("hides secret values but shows the site and username", () => {
    expect(valueInputKind(addedRow([], "site"))).toBe("text");
    expect(valueInputKind(addedRow([], "username"))).toBe("text");
    expect(valueInputKind(addedRow([], "password"))).toBe("hidden");
    expect(valueInputKind({ ...addedRow([], "KEY"), file: true })).toBe("file");
  });
});
