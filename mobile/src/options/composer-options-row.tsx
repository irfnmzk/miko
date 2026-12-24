import { useNavigation } from "@react-navigation/native";
import type { NativeStackNavigationProp } from "@react-navigation/native-stack";
import { Monitor } from "lucide-react-native";
import { View } from "react-native";

import type { Routes } from "@/navigation/routes";
import { ComposerInlineControl } from "@/options/composer-inline-control";
import { ProviderIcon } from "@/options/provider-icon";
import { useComposerOptions } from "@/options/use-composer-options";
import { Spinner } from "@/ui/spinner";
import { useTokenColor } from "@/ui/use-token-color";
import { useServer } from "@/workspaces/server-context";

type Navigation = NativeStackNavigationProp<Routes>;

export function ComposerOptionsRow(props: { sessionId: string; botId: string }) {
  const navigation = useNavigation<Navigation>();
  const server = useServer();
  const iconColor = useTokenColor("text-muted-foreground");
  const options = useComposerOptions(props.sessionId, props.botId);
  if (!options.shown) return null;
  const { model } = options;
  return (
    <View className="flex-row items-center gap-1.5">
      <ComposerInlineControl
        accessibilityLabel={["Model and reasoning settings", model.name, model.effort]
          .filter(Boolean)
          .join(", ")}
        renderIcon={(size) => (
          <ProviderIcon harnessId={model.harnessId} logo={model.logo} size={size} />
        )}
        label={model.name}
        suffix={model.effort}
        onPress={() => navigation.navigate("Model", { server, sessionId: props.sessionId })}
      />
      <ComposerInlineControl
        accessibilityLabel={`Computer: ${options.computerText}`}
        renderIcon={(size) =>
          options.moving ? <Spinner size={size} /> : <Monitor size={size} color={iconColor} />
        }
        label={options.computerText}
        onPress={() => navigation.navigate("Computer", { server, botId: props.botId })}
      />
    </View>
  );
}
