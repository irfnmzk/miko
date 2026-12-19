import { describe, expect, it } from "vite-plus/test";

import type { BackgroundCommand } from "~/api/types";
import {
  backgroundCountText,
  commandTitle,
  longestRunningText,
} from "~/features/background/background-summary";

const now = Date.parse("2026-12-19T10:10:00Z");

function command(id: string, startedAt: string, label = ""): BackgroundCommand {
  return { id, label, line: "make test", startedAt };
}

describe("background summary", () => {
  it("counts one command in the singular and more in the plural", () => {
    expect(backgroundCountText([command("job-1", "2026-12-19T10:09:00Z")])).toBe(
      "1 background command",
    );
    expect(
      backgroundCountText([
        command("job-1", "2026-12-19T10:09:00Z"),
        command("job-2", "2026-12-19T10:09:30Z"),
      ]),
    ).toBe("2 background commands");
  });

  it("shows how long the oldest command has run", () => {
    const commands = [
      command("job-1", "2026-12-19T10:07:15Z"),
      command("job-2", "2026-12-19T10:09:50Z"),
    ];

    expect(longestRunningText(commands, now)).toBe("2m 45s");
  });

  it("names a command by its label and falls back to its command line", () => {
    expect(commandTitle(command("job-1", "2026-12-19T10:09:00Z", "API tests"))).toBe("API tests");
    expect(commandTitle(command("job-2", "2026-12-19T10:09:00Z"))).toBe("make test");
  });
});
