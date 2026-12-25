import {
  Brain,
  Eye,
  Globe,
  Hammer,
  ListTodo,
  type LucideIcon,
  Search,
  SquarePen,
  Terminal,
  Wrench,
} from "lucide-react-native";

import type { WorkEntryIconName } from "~/features/chat/work-entry-icon-name";

import { useTokenColor } from "@/ui/use-token-color";

const icons: Record<WorkEntryIconName, LucideIcon> = {
  brain: Brain,
  eye: Eye,
  globe: Globe,
  hammer: Hammer,
  "list-todo": ListTodo,
  search: Search,
  "square-pen": SquarePen,
  terminal: Terminal,
  wrench: Wrench,
};

export function WorkEntryIcon(props: { name: WorkEntryIconName; failed?: boolean }) {
  const muted = useTokenColor("text-muted-foreground");
  const failed = useTokenColor("text-error-foreground");
  const Icon = icons[props.name];
  return <Icon size={16} color={props.failed ? failed : muted} />;
}
