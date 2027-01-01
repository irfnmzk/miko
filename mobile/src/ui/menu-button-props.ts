import type { LucideIcon } from "lucide-react-native";

export interface MenuAction {
  id: string;
  title: string;
  icon: LucideIcon;
  separatorBefore?: boolean;
}

export interface MenuButtonProps {
  icon: LucideIcon;
  label: string;
  actions: MenuAction[];
  onSelect: (id: string) => void;
  disabled?: boolean;
  busy?: boolean;
  size?: number;
}
