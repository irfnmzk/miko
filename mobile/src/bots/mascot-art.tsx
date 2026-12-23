import Svg, { G, Path, Rect } from "react-native-svg";

import { type MascotMood, moodEyes, moodMouth } from "~/features/bots/mascot-mood";
import { type Mascot, mascotTileColors } from "~/features/bots/mascot-parts";
import { slimeFace, slimeFrames } from "~/features/bots/slime-outline";

import { MascotEyesArt, MascotMouthArt } from "@/bots/mascot-face";

function Sprout(props: { topY: number }) {
  const { topY } = props;
  return (
    <G>
      <Path d={`M50 ${topY + 3} v-8`} stroke="#ffffff" strokeWidth={3.6} strokeLinecap="round" />
      <Path
        d={`M50 ${topY - 4} q-12 -8 -15 2 q9 4 15 -2z M50 ${topY - 6} q11 -9 15 1 q-9 5 -15 -1z`}
        fill="#ffffff"
      />
    </G>
  );
}

export function MascotArt(props: { mascot: Mascot; mood?: MascotMood; size: number }) {
  const { mascot } = props;
  const mood = props.mood ?? "idle";
  const tile = mascotTileColors[mascot.color];
  const face = slimeFace(mascot.shape);
  return (
    <Svg width={props.size} height={props.size} viewBox="0 0 100 100" accessible={false}>
      <Rect width={100} height={100} rx={22} fill={tile} />
      {mascot.shape === "sprout" ? <Sprout topY={face.topY} /> : null}
      <Path d={slimeFrames(mascot.shape)[0] ?? ""} fill="#ffffff" />
      <MascotEyesArt
        eyes={moodEyes(mood, mascot.eyes)}
        y={face.eyesY}
        spread={face.spread}
        ink={tile}
      />
      <MascotMouthArt mouth={moodMouth(mood, mascot.mouth)} y={face.mouthY} ink={tile} />
    </Svg>
  );
}
