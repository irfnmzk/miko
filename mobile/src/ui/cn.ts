import { type ClassNameValue, extendTailwindMerge } from "tailwind-merge";

const twMerge = extendTailwindMerge({
  extend: {
    theme: {
      text: ["title", "heading", "subheading", "label", "chat", "wordmark"],
    },
  },
});

export function cn(...classes: ClassNameValue[]): string {
  return twMerge(classes);
}
