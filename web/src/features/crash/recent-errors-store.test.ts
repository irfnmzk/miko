import { beforeEach, describe, expect, it } from "vite-plus/test";

import { rememberError, useRecentErrorsStore } from "~/features/crash/recent-errors-store";

describe("rememberError", () => {
  beforeEach(() => {
    useRecentErrorsStore.setState({ errors: [] });
  });

  it("keeps the details of each error", () => {
    rememberError("chunk failed");

    expect(useRecentErrorsStore.getState().errors).toEqual(["chunk failed"]);
  });

  it("keeps only the last five errors", () => {
    for (const number of [1, 2, 3, 4, 5, 6, 7]) rememberError(`error ${number}`);

    expect(useRecentErrorsStore.getState().errors).toEqual([
      "error 3",
      "error 4",
      "error 5",
      "error 6",
      "error 7",
    ]);
  });
});
