import { describe, expect, it } from "vite-plus/test";

import { memberFixture } from "~/features/members/member-fixture";
import {
  memberName,
  otherMembers,
  personInitial,
  possessive,
  senderLabel,
} from "~/features/members/member-names";

const members = [
  memberFixture({ id: "me", name: "Irfan", me: true }),
  memberFixture({ id: "rina", name: "Rina" }),
  memberFixture({ id: "new", name: "" }),
];

describe("member names", () => {
  it("names a person by their member id", () => {
    expect(memberName(members, "rina")).toBe("Rina");
  });

  it("calls people without a name or no longer in the workspace someone", () => {
    expect(memberName(members, "new")).toBe("Someone");
    expect(memberName(members, "gone")).toBe("Someone");
  });

  it("labels a bot with its owner's name", () => {
    expect(possessive("Rina")).toBe("Rina's");
    expect(possessive("James")).toBe("James'");
  });

  it("shows the sender of a message only when someone else wrote it", () => {
    expect(senderLabel(members, "rina", "me")).toBe("Rina");
    expect(senderLabel(members, "me", "me")).toBeNull();
    expect(senderLabel(members, undefined, "me")).toBeNull();
    expect(senderLabel(members, "", "me")).toBeNull();
  });

  it("leaves you out of the people you can add", () => {
    expect(otherMembers(members, "me").map((member) => member.id)).toEqual(["rina", "new"]);
  });

  it("shows a person's first letter as their picture", () => {
    expect(personInitial("rina")).toBe("R");
    expect(personInitial("")).toBe("?");
  });
});
