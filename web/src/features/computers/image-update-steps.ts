import type { ImageUpdate, UpdateStep } from "~/api/types";

export type UpdateRuntime = "docker" | "podman" | "kubernetes";

export const updateRuntimes: { value: UpdateRuntime; label: string }[] = [
  { value: "docker", label: "Docker" },
  { value: "podman", label: "Podman" },
  { value: "kubernetes", label: "Kubernetes" },
];

export function stepsFor(update: ImageUpdate, runtime: UpdateRuntime): UpdateStep[] {
  return update[runtime];
}

export function asUpdateRuntime(value: unknown): UpdateRuntime | null {
  return updateRuntimes.find((runtime) => runtime.value === value)?.value ?? null;
}
