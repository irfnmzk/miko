import { describe, expect, it } from "vite-plus/test";

import {
  composerDraft,
  saveComposerDraft,
  useComposerDraftStore,
} from "@/chat/composer-draft-store";

describe("composer drafts", () => {
  it("keeps each session's draft until it is sent", () => {
    useComposerDraftStore.setState({ drafts: {} });

    saveComposerDraft("first", "Finish this later");
    saveComposerDraft("second", "Keep this too");

    expect(composerDraft("first")).toBe("Finish this later");
    expect(composerDraft("second")).toBe("Keep this too");

    saveComposerDraft("first", "");

    expect(composerDraft("first")).toBeNull();
    expect(composerDraft("second")).toBe("Keep this too");
  });
});
