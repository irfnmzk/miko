import { useEffect, useState } from "react";

function tinted(xml: string, color: string): string {
  return xml.replace("<svg", `<svg fill="${color}"`);
}

export function useLogoXml(url: string, color: string): string | null {
  const [xml, setXml] = useState<string | null>(null);

  useEffect(() => {
    let current = true;
    fetch(url)
      .then((response) => (response.ok ? response.text() : null))
      .then((text) => {
        if (current) setXml(text);
      })
      .catch(() => {
        if (current) setXml(null);
      });
    return () => {
      current = false;
    };
  }, [url]);

  return xml === null ? null : tinted(xml, color);
}
