import { beforeEach, describe, expect, it } from "vite-plus/test";

import { applyNativeStatus } from "@/updates/install-update";
import { useUpdatesStore } from "@/updates/updates-store";

describe("applyNativeStatus", () => {
  beforeEach(() => {
    useUpdatesStore.setState({
      available: null,
      checkedAt: 0,
      phase: "idle",
      progress: 0,
      error: "",
    });
  });

  it("keeps each download progress update from the native updater", () => {
    applyNativeStatus({ phase: "downloading", progress: 1 });
    expect(useUpdatesStore.getState()).toMatchObject({ phase: "downloading", progress: 1 });

    applyNativeStatus({ phase: "downloading", progress: 64 });
    expect(useUpdatesStore.getState()).toMatchObject({ phase: "downloading", progress: 64 });
  });
});
