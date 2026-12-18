import type { SlimeShape } from "~/features/bots/slime-shapes";
import { slimeFrames } from "~/features/bots/slime-outline";

const easing = "0.45 0 0.55 1";

export function SlimeBody({ shape, seconds }: { shape: SlimeShape; seconds: number }) {
  const frames = slimeFrames(shape);
  const first = frames[0] ?? "";
  if (seconds === 0) return <path d={first} fill="#ffffff" />;
  const values = [...frames, first].join(";");
  return (
    <path d={first} fill="#ffffff">
      <animate
        attributeName="d"
        dur={`${seconds}s`}
        repeatCount="indefinite"
        values={values}
        calcMode="spline"
        keySplines={frames.map(() => easing).join(";")}
      />
    </path>
  );
}
