import { createElement } from "react";
import { renderToStaticMarkup } from "react-dom/server";
import { afterEach, expect, test, vi } from "vitest";
import type { UserChain } from "../../../../api/types";
import type { PauseStatus } from "../../../../api/typex2";
import PausedSince from "./PausedSince";

const language = vi.hoisted(() => ({ current: "nl" }));
vi.mock("react-i18next", () => ({
  useTranslation: () => ({
    i18n: { language: language.current },
    t: (key: string, options?: { count?: number; defaultValue?: string }) =>
      key === "nDays"
        ? `${options?.count} days`
        : (options?.defaultValue ?? key),
  }),
}));
afterEach(() => vi.useRealTimers());

function render(pause: PauseStatus) {
  return renderToStaticMarkup(
    createElement(PausedSince, {
      userChain: {
        is_paused: true,
        paused_at: "2025-01-01",
        pause,
      } as UserChain,
    }),
  );
}

test("shows localized start and scheduled return together with duration", () => {
  vi.useFakeTimers();
  vi.setSystemTime(new Date("2026-10-21T12:00:00Z"));
  const pause = {
    active: true,
    since: "2026-09-12T12:00:00Z",
    until: "2026-11-12T12:00:00Z",
    indefinite: false,
  };
  language.current = "nl";
  const html = render(pause);
  expect(html).toContain(">12-09-2026</time>");
  expect(html).toContain(">12-11-2026</time>");
  expect(html).toContain('data-tip="39 days"');
  expect(html).toContain("focus:tooltip-open");
  language.current = "en";
  expect(render(pause)).toContain(">09/12/2026</time>");
});

test("shows only reliable details and omits active members", () => {
  expect(render({ active: false, indefinite: false })).toBe("");
  const indefinite = render({ active: true, indefinite: true });
  expect(indefinite).toContain("Paused indefinitely");
  expect(indefinite).not.toContain("<time");
  expect(indefinite).not.toContain("data-tip");
  expect(
    render({ active: true, indefinite: false, until: "2027-01-20T12:00:00Z" }),
  ).toContain("Paused until");
});
