import { drawQr } from "~/lib/qr-path";

export function QrCode({
  value,
  size = 224,
  title,
  className,
}: {
  value: string;
  size?: number;
  title: string;
  className?: string;
}) {
  const drawing = drawQr(value, 4);

  return (
    <svg
      xmlns="http://www.w3.org/2000/svg"
      viewBox={`0 0 ${drawing.size} ${drawing.size}`}
      width={size}
      height={size}
      shapeRendering="crispEdges"
      role="img"
      aria-label={title}
      className={className}
    >
      <title>{title}</title>
      <rect width={drawing.size} height={drawing.size} fill="#fff" />
      <path d={drawing.path} fill="#000" />
    </svg>
  );
}
