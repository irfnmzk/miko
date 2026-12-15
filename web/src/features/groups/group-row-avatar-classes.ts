export interface GroupRowAvatarClasses {
  className: string;
  avatarClassName: string;
}

function overlapFor(shownCount: number, compact: boolean): string {
  if (shownCount < 2) return "";
  if (compact) return shownCount === 2 ? "-space-x-2" : "-space-x-3";
  return shownCount === 2 ? "-space-x-2 max-md:-space-x-4" : "-space-x-3.5 max-md:-space-x-6";
}

export function groupRowAvatarClasses(
  memberCount: number,
  compact: boolean,
): GroupRowAvatarClasses {
  const shownCount = Math.min(memberCount, 3);
  const width = compact ? "w-6" : "w-8";
  const avatarSize = compact ? "size-4" : "size-5";
  return {
    className: `${width} justify-center max-md:w-12 ${overlapFor(shownCount, compact)}`,
    avatarClassName: `${avatarSize} max-md:size-8 max-md:ring-background`,
  };
}
