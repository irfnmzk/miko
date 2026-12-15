import { useEffect, useState } from "react";

import { aboutMiko } from "~/api/client";
import type { AboutResponse } from "~/api/types";

export function useAbout(): AboutResponse | null {
  const [about, setAbout] = useState<AboutResponse | null>(null);
  useEffect(() => {
    let current = true;
    aboutMiko()
      .then((loaded) => {
        if (current) setAbout(loaded);
      })
      .catch(() => {});
    return () => {
      current = false;
    };
  }, []);
  return about;
}
