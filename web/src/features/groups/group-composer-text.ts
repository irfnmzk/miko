export function groupComposerPlaceholder(botCount: number): string {
  if (botCount === 0) return "Message the group";
  return "Mention a bot with @ to get a reply.";
}
