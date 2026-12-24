import { DropdownMenu, DropdownMenuItem, Host, RNHostView, Text } from "@expo/ui/jetpack-compose";
import { defaultMinSize, size, width } from "@expo/ui/jetpack-compose/modifiers";
import { Check } from "lucide-react-native";
import { useState } from "react";
import { Pressable, View } from "react-native";

import type { ChoiceMenuProps } from "@/ui/choice-menu-props";
import { ChoiceMenuRow } from "@/ui/choice-menu-row";
import { useDark } from "@/ui/use-dark";
import { useTokenColor } from "@/ui/use-token-color";

const iconSize = 20;

function CheckIcon(props: { shown: boolean; color: string }) {
  return (
    <RNHostView matchContents modifiers={[size(iconSize, iconSize)]}>
      <View pointerEvents="none" style={{ width: iconSize, height: iconSize }}>
        {props.shown ? <Check size={iconSize} color={props.color} /> : null}
      </View>
    </RNHostView>
  );
}

export function ChoiceMenu(props: ChoiceMenuProps) {
  const [open, setOpen] = useState(false);
  const dark = useDark();
  const card = useTokenColor("bg-grouped-card");
  const foreground = useTokenColor("text-foreground");
  const primary = useTokenColor("text-primary");

  function choose(id: string): void {
    setOpen(false);
    props.onChoose(id);
  }

  return (
    <Host colorScheme={dark ? "dark" : "light"} matchContents={{ vertical: true }}>
      <DropdownMenu
        expanded={open}
        onDismissRequest={() => setOpen(false)}
        color={card}
        cornerRadius={16}
      >
        <DropdownMenu.Trigger>
          <RNHostView matchContents={{ vertical: true }}>
            <Pressable
              accessibilityRole="button"
              accessibilityLabel={`${props.label}, ${props.value}`}
              onPress={() => setOpen(true)}
            >
              <ChoiceMenuRow label={props.label} value={props.value} isLast={props.isLast} />
            </Pressable>
          </RNHostView>
        </DropdownMenu.Trigger>
        <DropdownMenu.Items>
          {props.choices.map((choice) => (
            <DropdownMenuItem
              key={choice.id}
              onClick={() => choose(choice.id)}
              modifiers={[width(220), defaultMinSize({ minHeight: 48 })]}
            >
              <DropdownMenuItem.LeadingIcon>
                <CheckIcon shown={choice.selected} color={primary} />
              </DropdownMenuItem.LeadingIcon>
              <DropdownMenuItem.Text>
                <Text color={foreground} style={{ fontFamily: "Inter", fontSize: 16 }}>
                  {choice.label}
                </Text>
              </DropdownMenuItem.Text>
            </DropdownMenuItem>
          ))}
        </DropdownMenu.Items>
      </DropdownMenu>
    </Host>
  );
}
