import type { HomeTab } from "@/home/home-tabs";

export interface TabBarProps {
  selected: HomeTab;
  onSelect: (tab: HomeTab) => void;
}
