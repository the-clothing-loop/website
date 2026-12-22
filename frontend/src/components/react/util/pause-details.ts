import type { UserChain } from "../../../api/types";
import type { PauseStatus } from "../../../api/typex2";
import dayjs from "./dayjs";

export function getPauseDetails(
  chain: UserChain | undefined,
  pausedUntil?: string | null,
): PauseStatus | null {
  if (chain?.pause) return chain.pause.active ? chain.pause : null;

  // Older API responses and viewers without detailed pause permissions retain
  // the raw fields. Use them for status only, without guessing private dates.
  const until = pausedUntil ? dayjs(pausedUntil) : null;
  const general = !!until?.isValid() && until.isAfter(dayjs());
  if (!chain?.is_paused && !general) return null;
  return { active: true, indefinite: !!chain?.is_paused };
}
