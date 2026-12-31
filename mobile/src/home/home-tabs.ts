export const homeTabs = ["bots", "tasks", "settings"] as const;

export type HomeTab = (typeof homeTabs)[number];

export const homeTabTitles: Record<HomeTab, string> = {
  bots: "Bots",
  tasks: "All Tasks",
  settings: "Settings",
};

export const floatingTabs = { edge: 16, bottom: 6, shadow: 8, height: 56, tabWidth: 64 };

export function isHomeTab(value: string): value is HomeTab {
  return homeTabs.some((tab) => tab === value);
}

export function tabBarClearance(bottomInset: number): number {
  return bottomInset + floatingTabs.bottom + floatingTabs.height + floatingTabs.edge;
}
