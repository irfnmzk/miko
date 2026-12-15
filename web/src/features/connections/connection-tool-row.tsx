import type { ConnectionTool, ToolRule } from "~/api/types";
import { ToolRuleToggle } from "~/features/connections/tool-rule-toggle";

export function ConnectionToolRow({
  tool,
  onChange,
}: {
  tool: ConnectionTool;
  onChange: (rule: ToolRule) => void;
}) {
  return (
    <li className="flex min-w-0 items-center gap-3 px-4 py-2.5">
      <span className="flex min-w-0 flex-1 flex-col" title={tool.description}>
        <span className="truncate font-mono text-xs text-foreground">
          {tool.title || tool.name}
        </span>
        {tool.changed ? <span className="text-xs text-warning-foreground">Changed</span> : null}
      </span>
      <ToolRuleToggle tool={tool.name} rule={tool.rule} onChange={onChange} />
    </li>
  );
}
