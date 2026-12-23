import Svg, { Circle, G, Path, Rect } from "react-native-svg";

export function MikoLogo(props: { size: number }) {
  return (
    <Svg width={props.size} height={props.size} viewBox="0 0 512 512" accessible={false}>
      <Rect width={512} height={512} rx={123} fill="#d63a2f" />
      <G transform="scale(5.12)">
        <Path d="M18 29 q32 -9 64 0 l-2.2 7.5 q-29.8 -7 -59.6 0z" fill="#fff" />
        <Rect x={25} y={42} width={50} height={6} rx={2} fill="#fff" />
        <Rect x={30.5} y={33} width={7.5} height={47} rx={2} fill="#fff" />
        <Rect x={62} y={33} width={7.5} height={47} rx={2} fill="#fff" />
        <Circle cx={44.2} cy={61} r={3} fill="#fff" />
        <Circle cx={55.8} cy={61} r={3} fill="#fff" />
        <Path
          d="M46.6 68 q3.4 3 6.8 0"
          stroke="#fff"
          strokeWidth={2.6}
          fill="none"
          strokeLinecap="round"
        />
      </G>
    </Svg>
  );
}
