import type { App, CashHubStats } from "src/types";

// circleHeldMloki is what the node hosts for a sub-wallet: its own balance
// plus, for a circle, what its members' wallets hold. A circle's balance alone
// is only the part not yet with a member.
export function circleHeldMloki(
  app: Pick<App, "balance" | "circleAllocatedMloki">
): number {
  return app.balance + (app.circleAllocatedMloki ?? 0);
}

// splitNodeFunds divides the node's spendable balance between cash hubs,
// circles and what is left for the wallet itself. Hub, bill and circle balances
// are all claims on that one balance, never money on top of it.
export function splitNodeFunds(
  spendableMloki: number,
  cashStats: Pick<CashHubStats, "balance_mloki" | "backing_mloki"> | undefined,
  circles: Pick<App, "balance" | "circleAllocatedMloki">[]
) {
  // A minted bill's money has left its hub's balance and sits in the bill.
  const cashMloki =
    (cashStats?.balance_mloki ?? 0) + (cashStats?.backing_mloki ?? 0);
  const circleMloki = circles.reduce((sum, c) => sum + circleHeldMloki(c), 0);
  return {
    totalMloki: spendableMloki,
    walletMloki: Math.max(0, spendableMloki - cashMloki - circleMloki),
    cashMloki,
    circleMloki,
  };
}

// cashHubState is one hub's row in the Cash Hubs list, or undefined until the
// stats that decide it have loaded.
export function cashHubState(
  stats: Pick<CashHubStats, "per_hub"> | undefined,
  hubAppId: number
): { outstanding: number; shortfall: number } | undefined {
  if (!stats) {
    return undefined;
  }
  const hub = stats.per_hub.find((h) => h.hub_app_id === hubAppId);
  return {
    outstanding: hub?.outstanding_mloki ?? 0,
    shortfall: hub?.shortfall_mloki ?? 0,
  };
}
