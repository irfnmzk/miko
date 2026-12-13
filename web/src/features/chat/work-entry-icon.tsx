import {
  BrainIcon,
  EyeIcon,
  GlobeIcon,
  HammerIcon,
  type LucideIcon,
  ListTodoIcon,
  SearchIcon,
  SquarePenIcon,
  TerminalIcon,
  WrenchIcon,
} from "lucide-react";

import type { WorkEntryIconName } from "~/features/chat/work-entry-icon-name";

const icons: Record<WorkEntryIconName, LucideIcon> = {
  brain: BrainIcon,
  eye: EyeIcon,
  globe: GlobeIcon,
  hammer: HammerIcon,
  "list-todo": ListTodoIcon,
  search: SearchIcon,
  "square-pen": SquarePenIcon,
  terminal: TerminalIcon,
  wrench: WrenchIcon,
};

export function WorkEntryIcon({ name, className }: { name: WorkEntryIconName; className: string }) {
  const Icon = icons[name];
  return <Icon className={className} aria-hidden />;
}
