import { describe, expect, it } from "vite-plus/test";

import { groupRowAvatarClasses } from "~/features/groups/group-row-avatar-classes";

describe("groupRowAvatarClasses", () => {
  it("fits two or three pictures into a bot picture's width", () => {
    expect(groupRowAvatarClasses(2, false).className).toContain("w-8");
    expect(groupRowAvatarClasses(2, false).className).toContain("-space-x-2");
    expect(groupRowAvatarClasses(5, false).className).toContain("-space-x-3.5");
  });

  it("uses the small width for a row without a preview", () => {
    const classes = groupRowAvatarClasses(3, true);

    expect(classes.className).toContain("w-6");
    expect(classes.avatarClassName).toContain("size-4");
  });
});
