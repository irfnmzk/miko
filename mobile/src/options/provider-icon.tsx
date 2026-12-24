import { View } from "react-native";
import { SvgXml } from "react-native-svg";

import { HarnessIcon } from "@/options/harness-icon";
import { useLogoXml } from "@/options/use-logo-xml";
import { useTokenColor } from "@/ui/use-token-color";
import { useServer } from "@/workspaces/server-context";

const cliHarnessIds = new Set(["claude", "codex", "antigravity"]);

function hasOwnIcon(harnessId: string, logo: string): boolean {
  return harnessId === "kiro" || (cliHarnessIds.has(harnessId) && logo === "");
}

function logoUrl(server: string, logo: string): string {
  return `${server}/logos/${encodeURIComponent(logo)}.svg`;
}

function ModelLogo(props: { logo: string; size: number; color: string }) {
  const xml = useLogoXml(logoUrl(useServer(), props.logo), props.color);
  return (
    <View style={{ width: props.size, height: props.size }}>
      {xml === null ? null : (
        <SvgXml xml={xml} width={props.size} height={props.size} color={props.color} />
      )}
    </View>
  );
}

export function ProviderIcon(props: { harnessId: string; logo: string; size: number }) {
  const color = useTokenColor("text-foreground");
  if (hasOwnIcon(props.harnessId, props.logo) || props.logo === "") {
    return <HarnessIcon harnessId={props.harnessId} size={props.size} color={color} />;
  }
  return <ModelLogo logo={props.logo} size={props.size} color={color} />;
}
