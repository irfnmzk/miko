import type { LucideIcon } from "lucide-react-native";

export interface MenuAction {
  id: string;
  title: string;
  icon: LucideIcon;
}

export interface MenuButtonProps {
  icon: LucideIcon;
  label: string;
  actions: MenuAction[];
  onSelect: (id: string) => void;
  disabled?: boolean;
}
