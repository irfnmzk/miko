import { describe, expect, it } from "vite-plus/test";

import { toolCallStep } from "~/features/chat/working-step";

describe("toolCallStep", () => {
  it("names web work in plain words", () => {
    expect(toolCallStep("other", "web_search", "")).toBe("Searching the web");
    expect(toolCallStep("fetch", "Fetch URL", '{"url":"https://www.kompas.com/news/1"}')).toBe(
      "Reading kompas.com",
    );
    expect(toolCallStep("fetch", "Fetch URL", "")).toBe("Reading a web page");
  });

  it("names files by their name only, never their folder", () => {
    expect(toolCallStep("read", "Read File", '{"path":"/home/miko/bots/x/home/report.md"}')).toBe(
      "Reading report.md",
    );
    expect(toolCallStep("edit", "Write threads/t1/windah.md", "")).toBe("Writing windah.md");
  });

  it("describes commands without showing them", () => {
    expect(
      toolCallStep("execute", "Run Command", "browser open https://news.ycombinator.com"),
    ).toBe("Opening news.ycombinator.com");
    expect(toolCallStep("execute", "Run Command", "browser snapshot -i | head")).toBe(
      "Using the browser",
    );
    expect(toolCallStep("execute", "Run Command", "git -C ~/repos/miko fetch")).toBe(
      "Working with git",
    );
    expect(toolCallStep("execute", "Run Command", "du -sh ~/*")).toBe("Running a command");
  });

  it("names the bot's own tools and falls back to working", () => {
    expect(toolCallStep("other", "@miko/send_to_chat", "")).toBe("Posting in the group");
    expect(toolCallStep("other", "@miko/memory", "")).toBe("Saving to memory");
    expect(toolCallStep("other", "@miko/delete_routine", "")).toBe("Removing a routine");
    expect(toolCallStep("other", "@miko/cancel_takeover", "")).toBe("Taking back the screen");
    expect(toolCallStep("other", "@miko/something_new", "")).toBe("Working");
    expect(toolCallStep("other", "Tool Load", "")).toBe("Working");
  });
});
