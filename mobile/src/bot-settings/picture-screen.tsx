import { useNavigation, type RouteProp, useRoute } from "@react-navigation/native";
import { Dices } from "lucide-react-native";
import { Pressable, ScrollView, View } from "react-native";

import type { BotPicture } from "~/api/types";
import {
  type Mascot,
  mascotColorNames,
  mascotEyes,
  mascotMouths,
  mascotPartLabel,
  mascotShapes,
  mascotTileColors,
  randomMascot,
  toMascot,
} from "~/features/bots/mascot-parts";

import { useBotSettings } from "@/bot-settings/use-bot-settings";
import { MascotArt } from "@/bots/mascot-art";
import type { Routes } from "@/navigation/routes";
import { Button } from "@/ui/button";
import { cn } from "@/ui/cn";
import { ErrorLine } from "@/ui/error-line";
import { ListSection } from "@/ui/list-section";
import { ScreenFrame } from "@/ui/screen-frame";
import { useLatestSave } from "@/ui/use-latest-save";
import { ServerProvider } from "@/workspaces/server-context";

type Part = "shape" | "eyes" | "mouth";

function Choice(props: {
  label: string;
  chosen: boolean;
  onPress: () => void;
  children: React.ReactNode;
}) {
  return (
    <Pressable
      onPress={props.onPress}
      accessibilityRole="radio"
      accessibilityLabel={props.label}
      accessibilityState={{ selected: props.chosen }}
      className={cn(
        "size-14 items-center justify-center rounded-2xl border-2",
        props.chosen ? "border-primary" : "border-transparent",
      )}
    >
      {props.children}
    </Pressable>
  );
}

function PartGrid<K extends Part>(props: {
  title: string;
  part: K;
  choices: readonly Mascot[K][];
  mascot: Mascot;
  onChange: (mascot: Mascot) => void;
}) {
  return (
    <ListSection title={props.title}>
      <View className="flex-row flex-wrap gap-1 p-2">
        {props.choices.map((choice) => (
          <Choice
            key={choice}
            label={mascotPartLabel(choice)}
            chosen={props.mascot[props.part] === choice}
            onPress={() => props.onChange({ ...props.mascot, [props.part]: choice })}
          >
            <MascotArt mascot={{ ...props.mascot, [props.part]: choice }} size={44} />
          </Choice>
        ))}
      </View>
    </ListSection>
  );
}

function ColorGrid(props: { mascot: Mascot; onChange: (mascot: Mascot) => void }) {
  return (
    <ListSection title="Color">
      <View className="flex-row flex-wrap gap-1 p-2">
        {mascotColorNames.map((color) => (
          <Choice
            key={color}
            label={mascotPartLabel(color)}
            chosen={props.mascot.color === color}
            onPress={() => props.onChange({ ...props.mascot, color })}
          >
            <View
              className="size-8 rounded-full"
              style={{ backgroundColor: mascotTileColors[color] }}
            />
          </Choice>
        ))}
      </View>
    </ListSection>
  );
}

function PictureBody(props: { botId: string }) {
  const settings = useBotSettings(props.botId);
  const picture = useLatestSave<BotPicture | undefined>(settings.bot?.picture, (next) =>
    settings.update({ picture: next }),
  );
  if (settings.bot === undefined || picture.value === undefined) return null;
  const mascot = toMascot(picture.value);
  const choose = (next: Mascot) => void picture.change(next);
  return (
    <ScrollView contentContainerClassName="gap-6 px-4 pt-6 pb-10">
      <View className="items-center gap-4">
        <MascotArt mascot={mascot} size={112} />
        <Button
          label="Reroll"
          icon={Dices}
          tone="secondary"
          onPress={() => choose(randomMascot())}
        />
        <ErrorLine message={settings.error} />
      </View>
      <PartGrid
        title="Shape"
        part="shape"
        choices={mascotShapes}
        mascot={mascot}
        onChange={choose}
      />
      <PartGrid title="Eyes" part="eyes" choices={mascotEyes} mascot={mascot} onChange={choose} />
      <PartGrid
        title="Mouth"
        part="mouth"
        choices={mascotMouths}
        mascot={mascot}
        onChange={choose}
      />
      <ColorGrid mascot={mascot} onChange={choose} />
    </ScrollView>
  );
}

export function PictureScreen() {
  const navigation = useNavigation();
  const { params } = useRoute<RouteProp<Routes, "BotPicture">>();
  return (
    <ServerProvider server={params.server}>
      <ScreenFrame title="Picture" onBack={() => navigation.goBack()}>
        <PictureBody botId={params.botId} />
      </ScreenFrame>
    </ServerProvider>
  );
}
