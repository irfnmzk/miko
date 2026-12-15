import { GaugeIcon, InfoIcon, type LucideIcon, PlugIcon, ServerIcon } from "lucide-react";

import type { SettingsSection } from "~/state/settings-store";

export const settingsSections: { section: SettingsSection; label: string; icon: LucideIcon }[] = [
  { section: "connections", label: "Connections", icon: PlugIcon },
  { section: "computers", label: "Computers", icon: ServerIcon },
  { section: "usage", label: "Usage", icon: GaugeIcon },
  { section: "about", label: "About", icon: InfoIcon },
];
