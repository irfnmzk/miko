import { Download } from "lucide-react-native";

import { ListRow } from "@/ui/list-row";
import { installUpdate } from "@/updates/install-update";
import { updateRowText } from "@/updates/update-row-text";
import { useUpdatesStore } from "@/updates/updates-store";

export function UpdateRow() {
  const available = useUpdatesStore((state) => state.available);
  const phase = useUpdatesStore((state) => state.phase);
  const progress = useUpdatesStore((state) => state.progress);
  const error = useUpdatesStore((state) => state.error);
  if (available === null) return null;
  const text = updateRowText(available.version, phase, progress, error);
  return (
    <ListRow
      icon={Download}
      label={text.label}
      value={text.value}
      description={text.description}
      onPress={text.pressable ? () => void installUpdate() : undefined}
    />
  );
}
