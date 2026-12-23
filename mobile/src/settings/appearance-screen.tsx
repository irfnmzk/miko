import { useNavigation } from "@react-navigation/native";
import { Check } from "lucide-react-native";
import { ScrollView } from "react-native";

import {
  appearanceLabels,
  appearances,
  chooseAppearance,
  useAppearanceStore,
} from "@/settings/appearance-store";
import { ListRow } from "@/ui/list-row";
import { ListSection } from "@/ui/list-section";
import { ScreenFrame } from "@/ui/screen-frame";
import { useTokenColor } from "@/ui/use-token-color";

export function AppearanceScreen() {
  const navigation = useNavigation();
  const chosen = useAppearanceStore((state) => state.appearance);
  const check = useTokenColor("text-primary");
  return (
    <ScreenFrame title="Appearance" onBack={() => navigation.goBack()}>
      <ScrollView contentContainerClassName="gap-6 px-4 pt-6 pb-10">
        <ListSection title="Theme">
          {appearances.map((appearance) => (
            <ListRow
              key={appearance}
              label={appearanceLabels[appearance]}
              onPress={() => void chooseAppearance(appearance)}
              trailing={chosen === appearance ? <Check size={20} color={check} /> : null}
            />
          ))}
        </ListSection>
      </ScrollView>
    </ScreenFrame>
  );
}
