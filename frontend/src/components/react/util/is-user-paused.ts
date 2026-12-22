import type { User } from "../../../api/types";
import { getPauseDetails } from "./pause-details";

export default function isUserPaused(user: User, chainUID: string): boolean {
  const chain = user.chains.find((c) => c.chain_uid === chainUID);
  return getPauseDetails(chain, user.paused_until) !== null;
}
