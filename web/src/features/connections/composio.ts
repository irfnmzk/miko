export const composioUrl = "https://connect.composio.dev/mcp";

export function suggestsComposio(error: string | null): boolean {
  return error !== null && error.includes(composioUrl);
}
