import { describe, expect, it } from "vitest";
import type { User } from "../../../api/types";
import type { PauseStatus } from "../../../api/typex2";
import { getPausedDate, sortPausedMembers } from "./pausedMembers";

const member = (
  name: string,
  paused_at: string | null,
  created_at = "2026-01-01",
) =>
  ({
    name,
    email: `${name}@example.com`,
    chains: [
      { chain_uid: "other", is_paused: true, paused_at: "2026-11-09" },
      {
        chain_uid: "loop",
        is_paused: true,
        paused_at,
        created_at,
        pause: { active: true, since: paused_at, indefinite: true },
      },
    ],
  }) as User;

describe("paused members", () => {
  it("sorts the current loop's indefinite pauses oldest first, with unknown dates alphabetically last", () => {
    const users = [
      member("Old", "2026-09-01"),
      member("Unknown", null),
      member("New", "2026-11-01"),
      member("Invalid", "invalid"),
    ];
    expect(
      sortPausedMembers(users, "loop", "paused").map((u) => u.name),
    ).toEqual(["Old", "New", "Invalid", "Unknown"]);
    expect(users[0].name).toBe("Old");
  });
  it("groups pause statuses and sorts dates and names within each group", () => {
    const withPause = (name: string, pause: PauseStatus) => {
      const user = member(name, null);
      user.chains[1].pause = pause;
      return user;
    };
    const users = [
      withPause("Unknown Z", { active: true, indefinite: false }),
      withPause("Return later", {
        active: true,
        indefinite: false,
        until: "2027-03-01",
      }),
      withPause("Indefinite Z", { active: true, indefinite: true }),
      withPause("Scheduled newer", {
        active: true,
        indefinite: false,
        since: "2026-12-01",
        until: "2027-01-01",
      }),
      withPause("Indefinite newer", {
        active: true,
        indefinite: true,
        since: "2026-11-01",
      }),
      withPause("Unknown A", {
        active: true,
        indefinite: false,
        since: "invalid",
        until: "invalid",
      }),
      withPause("Return sooner", {
        active: true,
        indefinite: false,
        until: "2027-02-01",
      }),
      withPause("Indefinite A", { active: true, indefinite: true }),
      withPause("Scheduled older", {
        active: true,
        indefinite: false,
        since: "2026-08-01",
        until: "2027-04-01",
      }),
      withPause("Indefinite older", {
        active: true,
        indefinite: true,
        since: "2026-09-01",
      }),
    ];
    const expected = [
      "Indefinite older",
      "Indefinite newer",
      "Scheduled older",
      "Scheduled newer",
      "Indefinite A",
      "Indefinite Z",
      "Return sooner",
      "Return later",
      "Unknown A",
      "Unknown Z",
    ];
    expect(
      sortPausedMembers(users, "loop", "paused").map((u) => u.name),
    ).toEqual(expected);
    expect(
      sortPausedMembers(users, "loop", "paused-reverse").map((u) => u.name),
    ).toEqual([...expected].reverse());
  });
  it("retains signup-date and alphabetical sorting", () => {
    const users = [
      member("Z", "2026-11-01", "2026-01-01"),
      member("A", "2026-09-01", "2026-02-01"),
    ];
    for (const sort of ["name", "email", "date"] as const) {
      expect(sortPausedMembers(users, "loop", sort)[0].name).toBe("A");
    }
  });
  it("exports an unambiguous date only for an active pause in the selected loop", () => {
    const user = member("A", "2026-09-12T15:30:00Z");
    expect(getPausedDate(user, "loop")).toBe("2026-09-12");
    expect(getPausedDate(user, "missing")).toBe("");
    user.chains[1].pause = { active: false, indefinite: false };
    expect(getPausedDate(user, "loop")).toBe("");
    expect(getPausedDate(member("A", "invalid"), "loop")).toBe("");
  });
});
