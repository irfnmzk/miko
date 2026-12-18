export const slimeShapes = [
  "mochi",
  "drop",
  "bunny",
  "cat",
  "crown",
  "swirl",
  "peanut",
  "ghost",
  "puddle",
  "sprout",
] as const;

export type SlimeShape = (typeof slimeShapes)[number];

export interface SlimeBump {
  angle: number;
  width: number;
  height: number;
}

export interface SlimeSpec {
  width: number;
  height: number;
  bumps: SlimeBump[];
  pinch: number;
  swirl: boolean;
  wavyHem: boolean;
  faceLift: number;
}

const top = -Math.PI / 2;

function spec(width: number, height: number, change: Partial<SlimeSpec> = {}): SlimeSpec {
  return {
    width,
    height,
    bumps: [],
    pinch: 0,
    swirl: false,
    wavyHem: false,
    faceLift: 0,
    ...change,
  };
}

function pairOfBumps(offset: number, width: number, height: number): SlimeBump[] {
  return [
    { angle: top - offset, width, height },
    { angle: top + offset, width, height },
  ];
}

export const slimeSpecs: Readonly<Record<SlimeShape, SlimeSpec>> = {
  mochi: spec(34, 33),
  drop: spec(32, 31, { bumps: [{ angle: top, width: 0.2, height: 0.42 }] }),
  bunny: spec(32, 28, { bumps: pairOfBumps(0.36, 0.1, 0.95) }),
  cat: spec(34, 31, { bumps: pairOfBumps(0.72, 0.13, 0.36) }),
  crown: spec(34, 30, {
    bumps: [...pairOfBumps(0.62, 0.13, 0.28), { angle: top, width: 0.13, height: 0.34 }],
  }),
  swirl: spec(33, 31, { bumps: [{ angle: top + 0.2, width: 0.11, height: 0.55 }], swirl: true }),
  peanut: spec(30, 38, { pinch: 0.16, faceLift: 12 }),
  ghost: spec(32, 34, { wavyHem: true }),
  puddle: spec(38, 26, { bumps: [{ angle: top, width: 0.25, height: 0.3 }] }),
  sprout: spec(34, 30),
};
