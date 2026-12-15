import type { ToolRule } from "~/api/types";
import { ToolAllow, ToolAsk, ToolBlock } from "~/api/types";
import { ToggleGroup } from "~/components/ui/toggle-group";
import { ToggleGroupItem } from "~/components/ui/toggle-group-item";

const rules: { value: ToolRule; label: string }[] = [
  { value: ToolAsk, label: "Ask" },
  { value: ToolAllow, label: "Allow" },
  { value: ToolBlock, label: "Block" },
];

export function ToolRuleToggle({
  tool,
  rule,
  onChange,
}: {
  tool: string;
  rule: ToolRule;
  onChange: (rule: ToolRule) => void;
}) {
  return (
    <ToggleGroup
      aria-label={`Rule for ${tool}`}
      value={[rule]}
      onValueChange={(values) => {
        const next = rules.find((each) => each.value === values[0]);
        if (next !== undefined) onChange(next.value);
      }}
    >
      {rules.map((each) => (
        <ToggleGroupItem key={each.value} value={each.value} size="sm">
          {each.label}
        </ToggleGroupItem>
      ))}
    </ToggleGroup>
  );
}
