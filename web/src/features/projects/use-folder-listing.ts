import { useEffect, useState } from "react";

import { describeError, listFolders } from "~/api/client";
import type { FolderListing } from "~/api/types";

const listingDelayMs = 120;

interface FolderListingState {
  directory: string;
  listing: FolderListing | null;
  error: string | null;
}

export function useFolderListing(directory: string) {
  const [state, setState] = useState<FolderListingState>({
    directory: "",
    listing: null,
    error: null,
  });

  useEffect(() => {
    let cancelled = false;
    const timer = setTimeout(() => {
      listFolders(directory)
        .then((listing) => {
          if (!cancelled) setState({ directory, listing, error: null });
        })
        .catch((error: unknown) => {
          if (cancelled) return;
          setState({
            directory,
            listing: null,
            error: describeError(error, "Could not list folders."),
          });
        });
    }, listingDelayMs);
    return () => {
      cancelled = true;
      clearTimeout(timer);
    };
  }, [directory]);

  const current = state.directory === directory;
  return {
    listing: current ? state.listing : null,
    error: current ? state.error : null,
    loading: !current,
  };
}
