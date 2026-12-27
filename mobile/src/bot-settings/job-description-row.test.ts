import { createElement } from "react";
import { act, create, type ReactTestRenderer } from "react-test-renderer";
import { afterEach, beforeEach, describe, expect, it, vi } from "vite-plus/test";

const appText = vi.hoisted(() => ({
  AppText: (props: { children: string }) => createElement("AppText", props, props.children),
}));

vi.mock("react-native", () => ({ View: "View" }));
vi.mock("@/ui/app-text", () => appText);

import { JobDescriptionRow } from "@/bot-settings/job-description-row";

beforeEach(() => vi.stubGlobal("IS_REACT_ACT_ENVIRONMENT", true));
afterEach(() => vi.unstubAllGlobals());

function renderedText(job: string): string[] {
  let renderer!: ReactTestRenderer;
  act(() => {
    renderer = create(createElement(JobDescriptionRow, { job }));
  });
  return renderer.root.findAllByType(appText.AppText).map((node) => {
    if (typeof node.props.children !== "string") throw new Error("Expected text content.");
    return node.props.children;
  });
}

describe("JobDescriptionRow", () => {
  it("shows the job description under its label", () => {
    expect(renderedText("Keep the documentation accurate.")).toEqual([
      "Job description",
      "Keep the documentation accurate.",
    ]);
  });

  it("explains when the bot has no job description", () => {
    expect(renderedText("")).toEqual(["Job description", "Not set yet."]);
  });
});
