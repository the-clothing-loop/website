import { useTranslation } from "react-i18next";
import type { UserChain } from "../../../../api/types";
import dayjs from "../../util/dayjs";
import { getPauseDetails } from "../../util/pause-details";

export default function PausedSince({
  userChain,
  pausedUntil,
  plain = false,
}: {
  userChain: UserChain | undefined;
  pausedUntil?: string | null;
  plain?: boolean;
}) {
  const { t, i18n } = useTranslation();
  const pause = getPauseDetails(userChain, pausedUntil);
  if (!pause) return null;
  const formatDate = (date: string) =>
    dayjs(date).toDate().toLocaleDateString(i18n.language, {
      day: "2-digit",
      month: "2-digit",
      year: "numeric",
    });
  const duration = pause.since
    ? t("nDays", {
        count: Math.max(0, dayjs().diff(dayjs(pause.since), "days")),
      })
    : undefined;
  const className = plain
    ? undefined
    : "block text-xs font-normal text-grey mt-1";
  return (
    <span className={className}>
      {pause.since ? (
        <button
          type="button"
          className="tooltip focus:tooltip-open"
          data-tip={duration}
          aria-label={`${t("pausedSince")} ${formatDate(pause.since)}, ${duration}`}
        >
          {t("pausedSince")}{" "}
          <time dateTime={pause.since}>{formatDate(pause.since)}</time>
        </button>
      ) : null}
      {pause.since && (pause.until || pause.indefinite) ? " · " : null}
      {pause.until ? (
        <>
          {t(pause.since ? "pauseUntil" : "pausedUntil", {
            defaultValue: pause.since ? "Until" : "Paused until",
          })}{" "}
          <time dateTime={pause.until}>{formatDate(pause.until)}</time>
        </>
      ) : pause.indefinite ? (
        t(pause.since ? "pauseIndefinite" : "pausedIndefinitely", {
          defaultValue: pause.since ? "Indefinite" : "Paused indefinitely",
        })
      ) : !pause.since ? (
        t("pausedMembers")
      ) : null}
    </span>
  );
}
