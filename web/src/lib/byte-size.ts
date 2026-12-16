function oneDecimal(value: number): string {
  return String(Number(value.toFixed(1)));
}

export function formatBytes(sizeBytes: number): string {
  if (sizeBytes <= 0) return "0 bytes";
  const kilobytes = Math.max(1, Math.ceil(sizeBytes / 1024));
  if (kilobytes < 1024) return `${kilobytes} KB`;
  const megabytes = kilobytes / 1024;
  if (megabytes < 1024) return `${oneDecimal(megabytes)} MB`;
  return `${oneDecimal(megabytes / 1024)} GB`;
}

export function formatMegabytes(sizeMb: number): string {
  return formatBytes(sizeMb * 1024 * 1024);
}
