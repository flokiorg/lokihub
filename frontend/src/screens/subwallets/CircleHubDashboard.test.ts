import { createElement, ReactNode } from "react";
import { renderToStaticMarkup } from "react-dom/server";
import { MemoryRouter } from "react-router";
import i18n from "src/i18n";
import { afterAll, beforeAll, expect, it, vi } from "vitest";
import { CircleHubDashboard } from "src/screens/subwallets/CircleHubDashboard";
import { App, WalletCapabilities } from "src/types";

const state = vi.hoisted(() => {
  vi.stubGlobal("localStorage", { getItem: () => null });
  return { listings: [] as unknown[] };
});

// Every tab's content is rendered, so the test sees the Settings tab.
vi.mock("src/components/ui/tabs", () => {
  const all = ({ children }: { children?: ReactNode }) => children;
  return { Tabs: all, TabsContent: all, TabsList: all, TabsTrigger: all };
});
vi.mock("src/components/ui/dropdown-menu", () => {
  const all = ({ children }: { children?: ReactNode }) => children;
  return {
    DropdownMenu: all,
    DropdownMenuContent: all,
    DropdownMenuGroup: all,
    DropdownMenuItem: all,
    DropdownMenuSeparator: () => null,
    DropdownMenuTrigger: all,
  };
});
vi.mock("src/components/AppHeader", () => ({ default: () => null }));
vi.mock("src/components/circles/CircleHubOverview", () => ({
  CircleHubOverview: ({ discoverability }: { discoverability?: ReactNode }) =>
    discoverability,
}));
vi.mock("src/hooks/useCircleHubStats", () => ({
  useCircleHubStats: () => ({ data: { per_member: [], daily: [] } }),
}));
vi.mock("src/components/circles/CircleAnalytics", () => ({
  CircleAnalytics: () => null,
}));
vi.mock("src/hooks/useInfo", () => ({ useInfo: () => ({}) }));
vi.mock("src/hooks/useListings", async (original) => ({
  ...(await original<typeof import("src/hooks/useListings")>()),
  useListings: () => ({ data: state.listings }),
  useListingRelays: () => ({ data: { effective: ["wss://new.example"] } }),
}));

beforeAll(async () => {
  await i18n.changeLanguage("en");
  // React Router's links warn about being rendered on a server.
  vi.spyOn(console, "error").mockImplementation(() => {});
});
afterAll(() => vi.restoreAllMocks());

const render = () =>
  renderToStaticMarkup(
    createElement(
      MemoryRouter,
      null,
      createElement(CircleHubDashboard, {
        app: {
          id: 9,
          name: "Family",
          kind: "circle_hub",
          scopes: [],
          balance: 0,
        } as unknown as App,
        capabilities: { scopes: [] } as unknown as WalletCapabilities,
        refetchApp: () => {},
      })
    )
  );

const listing = {
  id: 3,
  hubAppId: 9,
  phase: "listed",
  status: "open",
  title: "Family circle",
  openRelays: [],
  lastCreatedAt: 1,
  languages: [],
  geohashes: [],
};

// The panel is the only place a listing can be paused, reopened, republished
// or unlisted.
it("manages the circle's listing from its own page", () => {
  state.listings = [listing];
  const html = render();
  expect(html).toContain("Where it&#x27;s published");
  expect(html).toContain(">Pause</button>");
  expect(html).toContain("Unlist");
  // The hero's link goes to that panel, not to the edit form.
  expect(html).toMatch(/<button[^>]*>Manage listing<\/button>/);

  state.listings = [{ ...listing, phase: "closing" }];
  expect(render()).toContain(">Reopen</button>");
});

it("offers to list a circle that is not listed", () => {
  state.listings = [];
  expect(render()).toMatch(
    /<a[^>]*href="\/apps\/9\/list-offer"[^>]*>List an offer<\/a>/
  );
});
