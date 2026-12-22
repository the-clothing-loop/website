import { expect, test, vi, afterEach } from "vitest";
import type { User, UserChain } from "../../../api/types";
import { getPauseDetails } from "./pause-details";
import isUserPaused from "./is-user-paused";
import { getPausedDate } from "./pausedMembers";

afterEach(() => vi.useRealTimers());

test("uses the server status ahead of legacy flags and dates", () => {
  const chain = {
    chain_uid: "example",
    is_paused: true,
    paused_at: "2025-01-01",
    pause: {
      active: true,
      scope: "both",
      since: null,
      until: null,
      indefinite: true,
    },
  } as UserChain;
  const user = { chains: [chain], paused_until: "2125-01-01" } as User;
  expect(isUserPaused(user, "example")).toBe(true);
  expect(getPausedDate(user, "example")).toBe("");
  expect(getPauseDetails(chain, user.paused_until)).toEqual(chain.pause);
  chain.pause = { active: false, indefinite: false };
  expect(isUserPaused(user, "example")).toBe(false);
});

test("retains status detection for legacy responses without guessing dates", () => {
  vi.useFakeTimers();
  vi.setSystemTime(new Date("2026-11-20T12:00:00Z"));
  expect(getPauseDetails(undefined, "2026-11-20T12:00:00Z")).toBeNull();
  expect(getPauseDetails(undefined, "invalid")).toBeNull();
  expect(getPauseDetails(undefined, "2026-11-21T21:08:00Z")).toEqual({
    active: true,
    indefinite: false,
  });
  expect(
    getPauseDetails({ is_paused: true, paused_at: "2025-01-01" } as UserChain),
  ).toEqual({ active: true, indefinite: true });
});
