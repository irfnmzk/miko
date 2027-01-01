import type { LucideIcon } from "lucide-react-native";

export type IconButtonVariant = "plain" | "header" | "primary" | "danger" | "tonal";

export interface IconButtonProps {
  icon: LucideIcon;
  label: string;
  onPress: () => void;
  variant?: IconButtonVariant;
  disabled?: boolean;
  busy?: boolean;
  size?: number;
  small?: boolean;
}

export const iconTintClasses: Record<IconButtonVariant, string> = {
  plain: "text-foreground",
  header: "text-header-foreground",
  primary: "text-primary-foreground",
  danger: "text-primary-foreground",
  tonal: "text-foreground",
};
