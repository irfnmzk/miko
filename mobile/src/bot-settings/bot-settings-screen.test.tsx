import { createElement, type ReactNode } from "react";
import { act, create } from "react-test-renderer";
import { afterEach, beforeEach, describe, expect, it, vi } from "vite-plus/test";

import { botFixture } from "~/features/bots/bot-fixture";

const navigation = vi.hoisted(() => ({ navigate: vi.fn() }));
const connection = vi.hoisted(() => ({ server: "https://desk.example.test" }));
const alwaysAllow = vi.hoisted(() => vi.fn());

function ListRowProbe(props: Record<string, unknown>) {
  return createElement("ListRow", props);
}

vi.mock("@react-navigation/native", () => ({ useNavigation: () => navigation }));
vi.mock("@/bot-settings/use-always-allow", () => ({ useAlwaysAllow: alwaysAllow }));
vi.mock("@/ui/list-row", () => ({ ListRow: ListRowProbe }));
vi.mock("@/ui/list-section", () => ({
  ListSection: (props: { children?: ReactNode }) =>
    createElement("ListSection", props, props.children),
}));
vi.mock("@/workspaces/server-context", () => ({ useConnection: () => connection }));
vi.mock("@/ui/switch-row", () => ({ SwitchRow: () => null }));
vi.mock("@/ui/text-field-row", () => ({ TextFieldRow: () => null }));
vi.mock("@/ui/screen-frame", () => ({ ScreenFrame: () => null }));
vi.mock("@/ui/error-line", () => ({ ErrorLine: () => null }));
vi.mock("@/bot-settings/job-description-row", () => ({ JobDescriptionRow: () => null }));
vi.mock("@/bot-settings/sharing-section", () => ({ SharingSection: () => null }));
vi.mock("@/bot-settings/use-bot-settings", () => ({ useBotSettings: () => ({}) }));
vi.mock("@/bots/mascot-art", () => ({ MascotArt: () => null }));
vi.mock("@/options/use-composer-options", () => ({ useComposerOptions: () => ({}) }));
vi.mock("@/settings/bot-activity-store", () => ({ useBotActivityStore: () => false }));
vi.mock("@/ui/dialog", () => ({ confirm: vi.fn() }));
vi.mock("~/features/bots/mascot-parts", () => ({ toMascot: () => ({}) }));
vi.mock("~/features/vault/always-allow-description", () => ({
  alwaysAllowDescription: "Allows secret use.",
}));
vi.mock("lucide-react-native", () => ({}));
vi.mock("react-native", () => ({ ScrollView: () => null, View: () => null }));

import { SecretsSection } from "@/bot-settings/bot-settings-screen";

describe("SecretsSection", () => {
  beforeEach(() => {
    vi.stubGlobal("IS_REACT_ACT_ENVIRONMENT", true);
    vi.clearAllMocks();
    alwaysAllow.mockReturnValue({ alwaysAllow: true, error: "" });
  });

  afterEach(() => vi.unstubAllGlobals());

  it("routes Bot Settings through the reviewed picker instead of a direct toggle", async () => {
    let renderer!: ReturnType<typeof create>;
    await act(async () => {
      renderer = create(createElement(SecretsSection, { bot: botFixture({ id: "bot" }) }));
    });
    const row = renderer.root.findByType(ListRowProbe);

    expect(row.props.value).toBe("On");
    expect(row.props.onChange).toBeUndefined();
    await act(async () => {
      row.props.onPress();
    });
    expect(navigation.navigate).toHaveBeenCalledWith("ManageAlwaysAllow", {
      server: connection.server,
    });
  });
});
