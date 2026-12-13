import { useCallback, useEffect, useMemo, useRef, useState } from "react";

import { describeError, listFiles } from "~/api/client";
import type { FileListing } from "~/api/types";
import {
  flattenListings,
  treeEntryOf,
  withListing,
  type DirectoryListings,
} from "~/features/files/directory-listings";

function withoutKeys<Value>(map: ReadonlyMap<string, Value>, keys: readonly string[]) {
  if (!keys.some((key) => map.has(key))) return map;
  const next = new Map(map);
  for (const key of keys) next.delete(key);
  return next;
}

function withoutItems(set: ReadonlySet<string>, items: readonly string[]) {
  if (!items.some((item) => set.has(item))) return set;
  const next = new Set(set);
  for (const item of items) next.delete(item);
  return next;
}

export function useDirectoryEntries(sessionId: string) {
  const [listings, setListings] = useState<DirectoryListings>(() => new Map());
  const [errors, setErrors] = useState<ReadonlyMap<string, string>>(() => new Map());
  const [pending, setPending] = useState(1);
  const [loadingDirectories, setLoadingDirectories] = useState<ReadonlySet<string>>(
    () => new Set([""]),
  );
  const listingsRef = useRef<DirectoryListings>(new Map());
  const requests = useRef(new Map<string, Promise<void>>());
  const active = useRef(true);

  const applyListing = useCallback((directoryPath: string, listing: FileListing) => {
    if (!active.current) return;
    const result = withListing(
      listingsRef.current,
      directoryPath,
      listing.entries.map(treeEntryOf),
    );
    if (result.listings !== listingsRef.current) {
      listingsRef.current = result.listings;
      setListings(result.listings);
    }
    setErrors((previous) => withoutKeys(previous, [directoryPath, ...result.removed]));
    setLoadingDirectories((previous) => withoutItems(previous, result.removed));
  }, []);

  const applyError = useCallback((directoryPath: string, error: unknown) => {
    if (!active.current) return;
    const message = describeError(error, "Unable to load folder.");
    setErrors((previous) => new Map(previous).set(directoryPath, message));
  }, []);

  const startRead = useCallback(
    (directoryPath: string, after: Promise<void>): Promise<void> => {
      const request: Promise<void> = after
        .then(() => listFiles(sessionId, directoryPath))
        .then(
          (listing) => applyListing(directoryPath, listing),
          (error: unknown) => applyError(directoryPath, error),
        )
        .finally(() => {
          if (requests.current.get(directoryPath) === request) {
            requests.current.delete(directoryPath);
          }
          if (!active.current) return;
          setPending((count) => count - 1);
          setLoadingDirectories((previous) => withoutItems(previous, [directoryPath]));
        });
      requests.current.set(directoryPath, request);
      return request;
    },
    [sessionId, applyListing, applyError],
  );

  const load = useCallback(
    (directoryPath: string, refresh = false): Promise<void> => {
      const existing = requests.current.get(directoryPath);
      if (existing && !refresh) return existing;
      if (!refresh && listingsRef.current.has(directoryPath)) return Promise.resolve();
      setPending((count) => count + 1);
      if (!refresh) setLoadingDirectories((previous) => new Set(previous).add(directoryPath));
      return startRead(directoryPath, existing ?? Promise.resolve());
    },
    [startRead],
  );

  useEffect(() => {
    active.current = true;
    if (!requests.current.has("") && !listingsRef.current.has("")) {
      void startRead("", Promise.resolve());
    }
    return () => {
      active.current = false;
    };
  }, [startRead]);

  const refresh = useCallback(() => {
    for (const path of listingsRef.current.keys()) void load(path, true);
    for (const path of errors.keys()) void load(path, true);
  }, [load, errors]);

  const entries = useMemo(() => flattenListings(listings), [listings]);
  const reachableDirectories = new Set([
    "",
    ...entries.filter((entry) => entry.kind === "directory").map((entry) => entry.path),
  ]);

  return {
    entries,
    load,
    refresh,
    isPending: pending > 0,
    loadingDirectories,
    ready: listings.has(""),
    error: [...errors].find(([path]) => reachableDirectories.has(path))?.[1] ?? null,
  };
}
