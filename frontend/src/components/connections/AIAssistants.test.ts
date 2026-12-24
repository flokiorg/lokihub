import { createElement } from "react";
import { renderToStaticMarkup } from "react-dom/server";
import { MemoryRouter } from "react-router";
import { afterAll, beforeAll, expect, it, vi } from "vitest";
import AIAssistants from "src/components/connections/AIAssistants";

const hook = vi.hoisted(() => ({ state: {} as Record<string, unknown> }));
vi.mock("src/hooks/useAIAssistants", async (original) => ({
  ...(await original<typeof import("src/hooks/useAIAssistants")>()),
  useAIAssistants: () => ({
    assistants: [],
    pending: [],
    activity: [],
    loading: false,
    ...hook.state,
  }),
}));

// t() returns the default strings without an i18n instance; that and React
// Router's links on a server only add console noise.
beforeAll(() => {
  vi.spyOn(console, "warn").mockImplementation(() => {});
  vi.spyOn(console, "error").mockImplementation(() => {});
});
afterAll(() => vi.restoreAllMocks());

const render = (state: Record<string, unknown>) => {
  hook.state = state;
  return renderToStaticMarkup(
    createElement(MemoryRouter, null, createElement(AIAssistants))
  );
};

// A failed load used to show the defaults as if they were the settings: "not
// paused", a 10,000 loki limit and no assistants.
it("shows a failed load instead of made-up settings", () => {
  const html = render({ controls: undefined, loadError: "Unhandled route" });
  expect(html).toContain("Unhandled route");
  expect(html).not.toContain('role="switch"');
  expect(html).not.toContain("Connect an AI assistant to manage your hub");
});

it("keeps the known settings when a later refresh fails", () => {
  const html = render({ controls: { paused: true }, loadError: "offline" });
  expect(html).toContain("offline");
  expect(html).toContain('aria-checked="true"');
});
