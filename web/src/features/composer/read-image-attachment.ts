import type { NewAttachment } from "~/api/types";
import type { ComposerImage } from "~/features/composer/composer-images";

function readAsDataUrl(file: File): Promise<string> {
  return new Promise((resolve, reject) => {
    const reader = new FileReader();
    reader.addEventListener("load", () => {
      if (typeof reader.result === "string") resolve(reader.result);
      else reject(new Error("read failed"));
    });
    reader.addEventListener("error", () => reject(reader.error ?? new Error("read failed")));
    reader.readAsDataURL(file);
  });
}

export async function readImageAttachment(image: ComposerImage): Promise<NewAttachment> {
  const dataUrl = await readAsDataUrl(image.file);
  return {
    name: image.name,
    mimeType: image.mimeType,
    data: dataUrl.slice(dataUrl.indexOf(",") + 1),
  };
}
