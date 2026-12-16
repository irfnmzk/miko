import {
  InfoIcon,
  KeyRoundIcon,
  LaptopIcon,
  type LucideIcon,
  PlugIcon,
  ServerIcon,
} from "lucide-react";

import type { SettingsSection } from "~/state/settings-store";

export const settingsSections: { section: SettingsSection; label: string; icon: LucideIcon }[] = [
  { section: "connections", label: "Connections", icon: PlugIcon },
  { section: "computers", label: "Computers", icon: ServerIcon },
  { section: "providers", label: "Providers", icon: KeyRoundIcon },
  { section: "devices", label: "Devices", icon: LaptopIcon },
  { section: "about", label: "About", icon: InfoIcon },
];
