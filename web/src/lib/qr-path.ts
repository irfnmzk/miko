import { encode } from "uqr";

export interface QrDrawing {
  path: string;
  size: number;
}

function rowPath(row: boolean[], y: number, margin: number): string {
  const commands: string[] = [];
  let runStart = -1;
  for (let x = 0; x <= row.length; x += 1) {
    const dark = x < row.length && row[x] === true;
    if (dark && runStart === -1) runStart = x;
    if (dark || runStart === -1) continue;
    commands.push(`M${runStart + margin} ${y + margin}h${x - runStart}v1H${runStart + margin}z`);
    runStart = -1;
  }
  return commands.join("");
}

export function drawQr(value: string, margin: number): QrDrawing {
  const code = encode(value, { ecc: "M", border: 0 });
  const path = code.data.map((row, y) => rowPath(row, y, margin)).join("");
  return { path, size: code.size + margin * 2 };
}
