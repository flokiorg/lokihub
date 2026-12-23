import { createElement, FunctionComponent, ReactNode } from "react";
import { renderToStaticMarkup } from "react-dom/server";
import { MemoryRouter } from "react-router";
import i18n from "src/i18n";
import { afterAll, beforeAll, beforeEach, expect, it, vi } from "vitest";
import Home from "src/screens/Home";
import { CashHubList } from "src/screens/subwallets/CashHubList";
import { SubwalletList } from "src/screens/subwallets/SubwalletList";

// What the money screens print, over one node: 1,000 loki spendable, a cash
// hub that minted all of its 300 into bills, and a circle whose 200 are all
// with its members.
const data = vi.hoisted(() => {
  const store: Record<string, string> = {};
  vi.stubGlobal("localStorage", {
    getItem: (k: string) => store[k] ?? null,
    setItem: (k: string, v: string) => {
      store[k] = v;
    },
  });
  return { cashStats: undefined as unknown };
});
const cashStats = {
  outstanding_mloki: 300_000,
  outstanding_count: 3,
  minted_mloki: 300_000,
  redeemed_mloki: 0,
  returned_mloki: 0,
  fees_earned_mloki: 0,
  hubs_count: 1,
  balance_mloki: 0,
  backing_mloki: 300_000,
  shortfall_mloki: 0,
  expiry_buckets: [],
  per_hub: [
    {
      hub_app_id: 7,
      name: "Till",
      outstanding_mloki: 300_000,
      outstanding_count: 3,
      balance_mloki: 0,
      shortfall_mloki: 0,
    },
  ],
  median_time_to_redeem_secs: null,
  daily: [],
};
const cashHub = { id: 7, name: "Till", kind: "cash_hub", balance: 0 };
const circle = {
  id: 9,
  name: "Family",
  kind: "circle_hub",
  balance: 0,
  circleAllocatedMloki: 200_000,
  circleIdentity: { policy: "follow_set", providerPubkey: "", memberCount: 2 },
};

vi.mock("src/hooks/useCashHub", () => ({
  useAllCashHubStats: () => ({ data: data.cashStats }),
}));
vi.mock("src/hooks/useApps", () => ({
  useApps: (_limit: number, _page: number, filters: { kind?: string }) => {
    const apps = filters.kind === "circle_hub" ? [circle] : [cashHub, circle];
    return { data: { apps, totalCount: apps.length } };
  },
}));
vi.mock("src/hooks/useBalances", () => ({
  useBalances: () => ({
    data: { lightning: { totalSpendable: 1_000_000, totalReceivable: 0 } },
  }),
}));
vi.mock("src/hooks/useInfo", () => ({
  useInfo: () => ({ data: { currency: "LOKI" } }),
}));
vi.mock("src/hooks/useFiatRate", () => ({ useFiatRate: () => ({}) }));
vi.mock("src/hooks/useHubInfo", () => ({ useHubInfo: () => ({}) }));
vi.mock("src/hooks/useListings", () => ({ useListings: () => ({}) }));
vi.mock("src/hooks/useAppStore", () => ({
  useAppStore: () => ({ apps: [], loading: false }),
}));
vi.mock("src/hooks/useTransactions", () => ({
  useTransactions: () => ({}),
}));
vi.mock("src/screens/wallet/OnboardingChecklist", () => ({
  default: () => null,
}));
vi.mock("src/components/NostrAvatar", () => ({ NostrAvatar: () => null }));
vi.mock("src/components/AppHeader", () => ({ default: () => null }));
vi.mock("src/components/FormattedFlokicoinAmount", () => ({
  FormattedFlokicoinAmount: ({ amount }: { amount: number }): ReactNode =>
    `${amount / 1000} loki`,
}));

const text = (screen: FunctionComponent) =>
  renderToStaticMarkup(
    createElement(MemoryRouter, null, createElement(screen))
  ).replace(/(<[^>]+>|\s)+/g, " ");

beforeAll(async () => {
  await i18n.changeLanguage("en");
  // React Router's links warn about being rendered on a server.
  vi.spyOn(console, "error").mockImplementation(() => {});
});
afterAll(() => vi.restoreAllMocks());

beforeEach(() => {
  data.cashStats = cashStats;
});

it("Home shows the node's balance once, divided", () => {
  const page = text(Home);
  const amounts = page.match(/[\d.]+ loki/g)?.slice(0, 4);
  // total, wallet, cash hubs, circles
  expect(amounts).toEqual(["1000 loki", "500 loki", "300 loki", "200 loki"]);
});

it("a fully minted cash hub is covered", () => {
  const page = text(CashHubList);
  expect(page).toContain("Covered");
  expect(page).not.toContain("Underfunded In circulation");
});

it("a cash hub gets no verdict before its stats load", () => {
  data.cashStats = undefined;
  const page = text(CashHubList);
  expect(page).toContain("Till");
  expect(page).not.toContain("Covered");
  expect(page).not.toContain("In circulation");
});

it("a circle holds what its members hold", () => {
  const page = text(SubwalletList);
  expect(page).toMatch(/1 circle 200 loki/);
  expect(page).toMatch(/Held 200 loki/);
});
