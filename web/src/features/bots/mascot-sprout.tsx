export function MascotSprout({ topY }: { topY: number }) {
  return (
    <g className="mascot-sprout">
      <path d={`M50 ${topY + 3} v-8`} stroke="#ffffff" strokeWidth="3.6" strokeLinecap="round" />
      <path
        d={`M50 ${topY - 4} q-12 -8 -15 2 q9 4 15 -2z M50 ${topY - 6} q11 -9 15 1 q-9 5 -15 -1z`}
        fill="#ffffff"
      />
    </g>
  );
}
