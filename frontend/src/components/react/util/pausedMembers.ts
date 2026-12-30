import type { UID, User } from "../../../api/types";
import { getPauseDetails } from "./pause-details";

export function getPausedDate(user: User, chainUID: UID): string {
  const chain = user.chains.find((chain) => chain.chain_uid === chainUID);
  const pause = getPauseDetails(chain, user.paused_until);
  if (!pause?.since) return "";
  const date = new Date(pause.since);
  return Number.isNaN(date.getTime()) ? "" : date.toISOString().slice(0, 10);
}

export function sortPausedMembers(
  users: User[],
  chainUID: UID,
  sortBy: "name" | "email" | "date" | "paused" | "paused-reverse",
): User[] {
  if (sortBy === "paused" || sortBy === "paused-reverse") {
    const grouped = users
      .map((user) => {
        const chain = user.chains.find((chain) => chain.chain_uid === chainUID);
        const pause = getPauseDetails(chain, user.paused_until);
        const since = Date.parse(pause?.since ?? "");
        const until = Date.parse(pause?.until ?? "");
        const hasSince = Number.isFinite(since);
        const hasUntil = Number.isFinite(until);

        if (hasSince && pause?.indefinite)
          return { user, group: 0, date: since };
        if (hasSince) return { user, group: 1, date: since };
        if (pause?.indefinite) return { user, group: 2, date: 0 };
        if (hasUntil) return { user, group: 3, date: until };
        return { user, group: 4, date: 0 };
      })
      .sort(
        (a, b) =>
          a.group - b.group ||
          a.date - b.date ||
          (a.user.name ?? "").localeCompare(b.user.name ?? ""),
      )
      .map(({ user }) => user);
    return sortBy === "paused-reverse" ? grouped.reverse() : grouped;
  }

  return [...users].sort((a, b) => {
    if (sortBy === "name" || sortBy === "email") {
      return (a[sortBy] ?? "").localeCompare(b[sortBy] ?? "");
    }
    const timestamp = (user: User) => {
      const chain = user.chains.find((chain) => chain.chain_uid === chainUID);
      const value = chain?.created_at;
      const date = value ? Date.parse(value) : NaN;
      return Number.isNaN(date) ? -Infinity : date;
    };
    const left = timestamp(a);
    const right = timestamp(b);
    return left === right ? 0 : left > right ? -1 : 1;
  });
}
