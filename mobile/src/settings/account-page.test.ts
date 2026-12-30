import { createElement, type ReactNode } from "react";
import { act, create, type ReactTestRenderer } from "react-test-renderer";
import { afterEach, beforeEach, describe, expect, it, vi } from "vite-plus/test";

import type { HarnessCatalog, Me } from "~/api/types";
import { formatCredits } from "~/features/harnesses/kiro/usage-text";

interface AppTextProbeProps {
  accessibilityRole?: string;
  children?: ReactNode;
}

interface EmptyStateProbeProps {
  title: string;
  detail: string;
}

interface ListRowProbeProps {
  label: string;
  value?: string;
  description?: string;
  onPress?: () => void;
  accessibilityLabel?: string;
}

interface ListSectionProbeProps {
  title?: string;
  footer?: string;
  children: ReactNode;
}

const api = vi.hoisted(() => ({ getMe: vi.fn(), listHarnesses: vi.fn() }));

function AppTextProbe(props: AppTextProbeProps) {
  return createElement("AppText", props, props.children);
}

function EmptyStateProbe(props: EmptyStateProbeProps) {
  return createElement("EmptyState", props);
}

function ListRowProbe(props: ListRowProbeProps) {
  return createElement("ListRow", props);
}

function ListSectionProbe(props: ListSectionProbeProps) {
  return createElement("ListSection", props, props.children);
}

vi.mock("react-native", () => ({ ScrollView: "ScrollView" }));
vi.mock("@/api/endpoints", () => api);
vi.mock("@/settings/timestamp-text", () => ({ accountResetText: () => "Resets Jan 1, 2027." }));
vi.mock("@/settings/workspace-settings-api", () => ({ renameMe: vi.fn() }));
vi.mock("@/settings/use-settings-action", () => ({
  useSettingsAction: () => ({ busy: false, error: "", run: vi.fn() }),
}));
vi.mock("@/ui/app-text", () => ({ AppText: AppTextProbe }));
vi.mock("@/ui/empty-state", () => ({ EmptyState: EmptyStateProbe }));
vi.mock("@/ui/list-row", () => ({ ListRow: ListRowProbe }));
vi.mock("@/ui/list-section", () => ({ ListSection: ListSectionProbe }));
vi.mock("@/ui/text-field-row", () => ({ TextFieldRow: "TextFieldRow" }));
vi.mock("@/workspaces/server-context", () => ({
  useConnection: () => ({ server: "https://desk.example.test", token: "token" }),
}));

import { AccountPage } from "@/settings/account-page";

function meFixture(patch: Partial<Me> = {}): Me {
  return {
    id: "member",
    name: "Wiyanudin",
    role: "member",
    workspaceName: "Main Workspace",
    limits: {
      spend: { kiro: 100 },
      bots: 3,
      cpus: 4,
      memoryMb: 8192,
      computers: 2,
      storageMb: 5120,
      unlimited: false,
      spendResets: "2027-01-01T00:00:00Z",
    },
    usage: {
      spent: { kiro: 12.5, claude: 3 },
      bots: 1,
      cpus: 2,
      memoryMb: 4096,
      computers: 1,
      storageBytes: 1024 * 1024 * 1024,
    },
    hosting: {
      mode: "desktop",
      members: true,
      devices: true,
      standaloneComputers: true,
      localMachine: true,
      registerPc: true,
      phoneSharing: true,
    },
    ...patch,
  };
}

function harnessFixture(patch: Partial<HarnessCatalog> = {}): HarnessCatalog {
  return {
    id: "kiro",
    name: "Kiro",
    costUnit: "credits",
    available: true,
    problem: "",
    models: [],
    slashCommands: [],
    ...patch,
  };
}

function deferred<Value>() {
  let resolve!: (value: Value) => void;
  const promise = new Promise<Value>((complete) => {
    resolve = complete;
  });
  return { promise, resolve };
}

async function settle(): Promise<void> {
  await Promise.resolve();
  await Promise.resolve();
  await Promise.resolve();
}

async function renderAccount(): Promise<ReactTestRenderer> {
  let renderer!: ReactTestRenderer;
  await act(async () => {
    renderer = create(createElement(AccountPage));
    await settle();
  });
  return renderer;
}

function row(renderer: ReactTestRenderer, label: string) {
  const found = renderer.root
    .findAllByType(ListRowProbe)
    .find((entry) => entry.props.label === label);
  if (found === undefined) throw new Error(`Expected ${label}.`);
  return found;
}

function shownRows(renderer: ReactTestRenderer): string {
  return renderer.root
    .findAllByType(ListRowProbe)
    .flatMap((entry) =>
      [entry.props.label, entry.props.value, entry.props.description].filter(Boolean),
    )
    .join(" ");
}

beforeEach(() => {
  vi.stubGlobal("IS_REACT_ACT_ENVIRONMENT", true);
  api.getMe.mockReset();
  api.listHarnesses.mockReset();
  api.getMe.mockResolvedValue(meFixture());
  api.listHarnesses.mockResolvedValue([]);
});

afterEach(() => vi.unstubAllGlobals());

describe("AccountPage", () => {
  it("shows named public harness usage alongside every resource row", async () => {
    const kiroId = "private-kiro-account-id";
    const claudeId = "private-claude-account-id";
    const credential = "credential-secret@example.test";
    const me = meFixture({
      limits: { ...meFixture().limits, spend: { [kiroId]: 100, [claudeId]: 10 } },
      usage: { ...meFixture().usage, spent: { [kiroId]: 12.5, [claudeId]: 3 } },
    });
    api.getMe.mockResolvedValue(me);
    api.listHarnesses.mockResolvedValue([
      harnessFixture({ id: kiroId, name: "Kiro" }),
      harnessFixture({
        id: claudeId,
        name: "Claude Code",
        costUnit: "usd",
        problem: `Signed in with ${credential}.`,
      }),
    ]);

    const renderer = await renderAccount();
    const kiro = row(renderer, "Kiro");
    const claude = row(renderer, "Claude Code");

    expect(kiro.props.value).toBe(`${formatCredits(12.5)} of ${formatCredits(100)}`);
    expect(claude.props.value).toBe("$3.00 of $10.00");
    expect(kiro.props.onPress).toBeUndefined();
    expect(kiro.props.accessibilityLabel).toBeUndefined();
    expect(kiro.props.description).toBeUndefined();
    expect(renderer.root.findAllByType(ListRowProbe).map((entry) => entry.props.label)).toEqual([
      "Kiro",
      "Claude Code",
      "Bots",
      "Computers",
      "CPU",
      "Memory",
      "Storage",
    ]);
    expect(row(renderer, "Bots").props.value).toBe("1 of 3");
    expect(row(renderer, "Computers").props.value).toBe("1 of 2");
    expect(row(renderer, "CPU").props.value).toBe("2 of 4");
    expect(row(renderer, "Memory").props.value).toBe("4 of 8 GB");
    expect(row(renderer, "Storage").props.value).toBe("1 of 5 GB");

    const visible = shownRows(renderer);
    expect(visible).not.toContain(kiroId);
    expect(visible).not.toContain(claudeId);
    expect(visible).not.toContain(credential);
  });

  it("shows zero named usage without a limit and keeps resource rows for an empty catalog", async () => {
    const me = meFixture({
      limits: { ...meFixture().limits, spend: {} },
      usage: { ...meFixture().usage, spent: {} },
    });
    api.getMe.mockResolvedValue(me);
    api.listHarnesses.mockResolvedValue([harnessFixture()]);

    const withHarness = await renderAccount();
    expect(row(withHarness, "Kiro").props.value).toBe("0 · No limit");
    expect(row(withHarness, "Bots").props.value).toBe("1 of 3");

    api.listHarnesses.mockResolvedValue([]);
    const empty = await renderAccount();
    expect(empty.root.findAllByType(ListRowProbe).map((entry) => entry.props.label)).toEqual([
      "Bots",
      "Computers",
      "CPU",
      "Memory",
      "Storage",
    ]);
  });

  it("keeps resource usage visible while catalog usage loads", async () => {
    const loading = deferred<HarnessCatalog[]>();
    api.listHarnesses.mockReturnValue(loading.promise);

    const renderer = await renderAccount();
    const section = renderer.root
      .findAllByType(ListSectionProbe)
      .find((entry) => entry.props.title === "This month");

    expect(row(renderer, "Bots").props.value).toBe("1 of 3");
    expect(section?.props.footer).toContain("Reading harness usage.");

    await act(async () => {
      loading.resolve([harnessFixture()]);
      await settle();
    });

    expect(row(renderer, "Kiro").props.value).toBe(
      `${formatCredits(12.5)} of ${formatCredits(100)}`,
    );
  });

  it("announces a catalog failure without hiding resource usage", async () => {
    api.listHarnesses.mockRejectedValue(new Error("Harness catalog is unavailable."));

    const renderer = await renderAccount();
    const alert = renderer.root
      .findAllByType(AppTextProbe)
      .find((entry) => entry.props.accessibilityRole === "alert");

    expect(alert?.props.children).toBe("Harness catalog is unavailable.");
    expect(row(renderer, "Bots").props.value).toBe("1 of 3");
    expect(row(renderer, "Computers").props.value).toBe("1 of 2");
  });
});
