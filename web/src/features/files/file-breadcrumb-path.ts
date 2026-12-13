export interface FileBreadcrumb {
  label: string;
  path: string;
}

export function fileBreadcrumbs(rootLabel: string, path: string): FileBreadcrumb[] {
  const parts = path.split("/").filter(Boolean);
  return [
    { label: rootLabel, path: "" },
    ...parts.map((part, index) => ({ label: part, path: parts.slice(0, index + 1).join("/") })),
  ];
}
