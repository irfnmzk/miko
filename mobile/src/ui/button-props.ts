import type { LucideIcon } from "lucide-react-native";

export type ButtonTone = "primary" | "secondary" | "danger" | "text";

export interface ButtonProps {
  label: string;
  accessibilityLabel?: string;
  onPress: () => void;
  icon?: LucideIcon;
  tone?: ButtonTone;
  disabled?: boolean;
  busy?: boolean;
  fullWidth?: boolean;
  compact?: boolean;
}
