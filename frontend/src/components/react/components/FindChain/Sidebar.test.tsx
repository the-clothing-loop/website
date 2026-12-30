import { createElement } from "react";
import { renderToStaticMarkup } from "react-dom/server";
import { expect, test, vi } from "vitest";
import type { Chain } from "../../../../api/types";
import SideBar from "./Sidebar";

vi.mock("../../../../stores/auth", () => ({ $authUser: { get: () => null } }));
vi.mock("../../util/join-loop", () => ({ requestJoinLoop: vi.fn() }));
vi.mock("react-i18next", () => ({
  useTranslation: () => ({ t: (key: string) => key }),
}));

function render(total: Chain["total_members"], focused = true) {
  const chain = {
    uid: "sample",
    total_members: total,
    total_hosts: 1,
  } as Chain;
  return renderToStaticMarkup(
    createElement(SideBar, {
      mapClickedChains: [chain],
      visibleChains: [],
      focusedChain: focused ? chain : null,
      setFocusedChain: vi.fn(),
      open: true,
      setOpen: vi.fn(),
    }),
  );
}

test("the selected Loop shows its participant count even without a description", () => {
  const html = render(12);
  expect(html).toContain("participants</dt>");
  expect(html).toContain(">12</dd>");
  expect(render(0)).toContain(">0</dd>");
});

test("a missing total or collapsed Loop has no participant count", () => {
  expect(render(null)).not.toContain("participants");
  expect(render(undefined)).not.toContain("participants");
  expect(render(12, false)).not.toContain("participants");
});
