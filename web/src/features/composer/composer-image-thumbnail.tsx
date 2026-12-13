import { ImageIcon } from "lucide-react";
import { useState } from "react";

function showFile(file: File) {
  return (image: HTMLImageElement | null) => {
    if (image === null) return undefined;
    const url = URL.createObjectURL(file);
    image.src = url;
    return () => URL.revokeObjectURL(url);
  };
}

export function ComposerImageThumbnail({
  file,
  alt,
  className,
}: {
  file: File;
  alt: string;
  className: string;
}) {
  const [failedFile, setFailedFile] = useState<File | null>(null);

  if (failedFile === file) {
    return (
      <span
        role="img"
        aria-label="Image attachment"
        className="flex size-full items-center justify-center p-3 text-secondary-label"
      >
        <ImageIcon aria-hidden="true" className="size-4" />
      </span>
    );
  }
  return (
    <img ref={showFile(file)} alt={alt} onError={() => setFailedFile(file)} className={className} />
  );
}
