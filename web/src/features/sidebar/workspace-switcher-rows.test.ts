import { describe, expect, it } from "vite-plus/test";

import {
  currentTarget,
  serverHost,
  switcherRows,
  workspaceTitle,
} from "~/features/sidebar/workspace-switcher-rows";

const device = {
  mode: "server",
  server: "https://miko.example.ts.net",
  servers: ["https://miko.example.ts.net", "http://192.168.1.4:7420"],
  appVersion: null,
  update: null,
  pcs: [],
};

describe("workspace switcher", () => {
  it("lists this computer first, then every saved server by its host", () => {
    expect(switcherRows(device)).toEqual([
      { target: "local", title: "This computer", subtitle: "Runs here" },
      {
        target: "https://miko.example.ts.net",
        title: "miko.example.ts.net",
        subtitle: "Runs on miko.example.ts.net",
      },
      {
        target: "http://192.168.1.4:7420",
        title: "192.168.1.4:7420",
        subtitle: "Runs on 192.168.1.4:7420",
      },
    ]);
  });

  it("lists only this computer before the desktop app reports its state", () => {
    expect(switcherRows(null).map((row) => row.target)).toEqual(["local"]);
  });

  it("checks the server the app uses, or this computer when miko runs here", () => {
    expect(currentTarget(device)).toBe("https://miko.example.ts.net");
    expect(currentTarget({ ...device, mode: "local" })).toBe("local");
    expect(currentTarget({ ...device, mode: "" })).toBe("");
  });

  it("shows a server address that is not a url as it is", () => {
    expect(serverHost("not a url")).toBe("not a url");
  });

  it("calls an unnamed workspace miko", () => {
    expect(workspaceTitle("")).toBe("miko");
    expect(workspaceTitle(undefined)).toBe("miko");
    expect(workspaceTitle("Irfan's miko")).toBe("Irfan's miko");
  });
});
