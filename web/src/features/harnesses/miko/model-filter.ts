import type { EndpointModel } from "~/api/types";

export const modelsPerPage = 25;

export interface ModelPage {
  models: EndpointModel[];
  page: number;
  pageCount: number;
  label: string;
}

export function usableModels(models: readonly EndpointModel[]): EndpointModel[] {
  return models.filter((model) => model.tools);
}

export function addedModels(models: readonly EndpointModel[]): EndpointModel[] {
  return usableModels(models)
    .filter((model) => model.pinned)
    .toSorted((left, right) => left.name.localeCompare(right.name));
}

export function searchModels(models: readonly EndpointModel[], query: string): EndpointModel[] {
  const words = query.trim().toLowerCase().split(/\s+/).filter(Boolean);
  return usableModels(models)
    .filter((model) => words.every((word) => searchText(model).includes(word)))
    .toSorted((left, right) => left.name.localeCompare(right.name));
}

function searchText(model: EndpointModel): string {
  return `${model.name} ${model.modelId} ${model.endpointName}`.toLowerCase();
}

export function pageOf(models: readonly EndpointModel[], requested: number): ModelPage {
  const pageCount = Math.max(1, Math.ceil(models.length / modelsPerPage));
  const page = Math.min(Math.max(requested, 1), pageCount);
  const start = (page - 1) * modelsPerPage;
  const shown = models.slice(start, start + modelsPerPage);
  const label =
    models.length === 0 ? "" : `${start + 1}–${start + shown.length} of ${models.length}`;
  return { models: shown, page, pageCount, label };
}

export function formatContext(tokens: number): string {
  if (tokens <= 0) return "";
  if (tokens >= 1_000_000) return `${Number((tokens / 1_000_000).toFixed(1))}M context`;
  return `${Math.round(tokens / 1000)}K context`;
}

function vendorName(vendor: string): string {
  return vendor.replace(/^~/, "");
}

export function modelDetailLine(model: EndpointModel): string {
  return [vendorName(model.vendor) || model.endpointName, formatContext(model.contextLength)]
    .filter(Boolean)
    .join(" · ");
}

export function formatDollars(amount: number): string {
  if (amount > 0 && amount < 0.01) return "<$0.01";
  return `$${amount.toFixed(2)}`;
}
