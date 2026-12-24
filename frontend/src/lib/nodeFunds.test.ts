import { describe, expect, it } from "vitest";
import {
  cashHubState,
  circleHeldMloki,
  splitNodeFunds,
} from "src/lib/nodeFunds";

describe("splitNodeFunds", () => {
  it("divides the node's balance instead of adding to it", () => {
    const split = splitNodeFunds(
      1_000_000,
      { balance_mloki: 100_000, backing_mloki: 300_000 },
      [{ balance: 50_000, circleAllocatedMloki: 150_000 }, { balance: 20_000 }]
    );
    expect(split).toEqual({
      totalMloki: 1_000_000,
      walletMloki: 380_000,
      cashMloki: 400_000,
      circleMloki: 220_000,
    });
    expect(split.walletMloki + split.cashMloki + split.circleMloki).toBe(
      split.totalMloki
    );
  });

  it("never shows a negative wallet", () => {
    expect(
      splitNodeFunds(100, { balance_mloki: 500, backing_mloki: 0 }, [])
        .walletMloki
    ).toBe(0);
    expect(splitNodeFunds(100, undefined, []).walletMloki).toBe(100);
  });
});

describe("circleHeldMloki", () => {
  it("counts what the members hold", () => {
    expect(circleHeldMloki({ balance: 0, circleAllocatedMloki: 70_000 })).toBe(
      70_000
    );
    expect(circleHeldMloki({ balance: 5_000 })).toBe(5_000);
  });
});

describe("cashHubState", () => {
  const per_hub = [
    {
      hub_app_id: 7,
      name: "Fully minted",
      outstanding_mloki: 900_000,
      outstanding_count: 3,
      balance_mloki: 0,
      shortfall_mloki: 0,
    },
  ];

  it("takes the shortfall from the bills, not from the hub's balance", () => {
    expect(cashHubState({ per_hub }, 7)).toEqual({
      outstanding: 900_000,
      shortfall: 0,
    });
  });

  it("gives no verdict before the stats load", () => {
    expect(cashHubState(undefined, 7)).toBeUndefined();
  });
});
