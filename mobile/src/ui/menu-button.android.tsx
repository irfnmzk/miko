import {
  DropdownMenu,
  DropdownMenuItem,
  HorizontalDivider,
  Host,
  RNHostView,
  Text,
} from "@expo/ui/jetpack-compose";
import { defaultMinSize, size, width } from "@expo/ui/jetpack-compose/modifiers";
import { Fragment, useState } from "react";
import { View } from "react-native";
import { KeyboardController } from "react-native-keyboard-controller";

import { IconButton } from "@/ui/icon-button";
import type { MenuAction, MenuButtonProps } from "@/ui/menu-button-props";
import { useDark } from "@/ui/use-dark";
import { useTokenColor } from "@/ui/use-token-color";

const iconSize = 24;

function ActionIcon(props: { action: MenuAction; color: string }) {
  const Icon = props.action.icon;
  return (
    <RNHostView matchContents modifiers={[size(iconSize, iconSize)]}>
      <View
        pointerEvents="none"
        accessible={false}
        importantForAccessibility="no-hide-descendants"
        style={{ width: iconSize, height: iconSize }}
      >
        <Icon size={iconSize} color={props.color} />
      </View>
    </RNHostView>
  );
}

export function MenuButton(props: MenuButtonProps) {
  const [open, setOpen] = useState(false);
  const dark = useDark();
  const card = useTokenColor("bg-grouped-card");
  const border = useTokenColor("border");
  const foreground = useTokenColor("text-foreground");
  async function openMenu(): Promise<void> {
    if (KeyboardController.isVisible()) await KeyboardController.dismiss();
    setOpen(true);
  }

  function choose(id: string): void {
    setOpen(false);
    props.onSelect(id);
  }
  return (
    <Host colorScheme={dark ? "dark" : "light"} matchContents ignoreSafeAreaKeyboardInsets>
      <DropdownMenu
        expanded={open}
        onDismissRequest={() => setOpen(false)}
        color={card}
        cornerRadius={16}
      >
        <DropdownMenu.Trigger>
          <RNHostView matchContents>
            <IconButton
              icon={props.icon}
              label={props.label}
              small
              size={props.size}
              disabled={props.disabled || props.busy}
              busy={props.busy}
              onPress={() => void openMenu()}
            />
          </RNHostView>
        </DropdownMenu.Trigger>
        <DropdownMenu.Items>
          {props.actions.map((action) => (
            <Fragment key={action.id}>
              {action.separatorBefore ? <HorizontalDivider color={border} /> : null}
              <DropdownMenuItem
                onClick={() => choose(action.id)}
                modifiers={[width(220), defaultMinSize({ minHeight: 48 })]}
              >
                <DropdownMenuItem.LeadingIcon>
                  <ActionIcon action={action} color={foreground} />
                </DropdownMenuItem.LeadingIcon>
                <DropdownMenuItem.Text>
                  <Text color={foreground} style={{ fontFamily: "Inter", fontSize: 16 }}>
                    {action.title}
                  </Text>
                </DropdownMenuItem.Text>
              </DropdownMenuItem>
            </Fragment>
          ))}
        </DropdownMenu.Items>
      </DropdownMenu>
    </Host>
  );
}
