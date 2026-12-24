package api

import (
	"fmt"
	"time"

	"github.com/flokiorg/lokihub/constants"

	"github.com/flokiorg/lokihub/db"
	"github.com/flokiorg/lokihub/db/queries"
)

// circleAllocatedMloki is what each circle's member wallets hold between them,
// by circle_hub app id. It reads the same balances as GetCircleHubStats, so the
// circle list and a circle's own page agree.
func (api *api) circleAllocatedMloki(hubIDs []uint) (map[uint]int64, error) {
	if len(hubIDs) == 0 {
		return nil, nil
	}
	var members []db.App
	if err := api.db.Select("id", "parent_app_id").
		Where("parent_app_id IN ? AND parent_kind = ? AND kind = ?", hubIDs, db.ParentKindCircle, db.AppKindCircleWallet).
		Find(&members).Error; err != nil {
		return nil, fmt.Errorf("failed to list circle member wallets: %w", err)
	}
	memberIDs := make([]uint, 0, len(members))
	for _, m := range members {
		memberIDs = append(memberIDs, m.ID)
	}
	balances, err := queries.GetIsolatedBalancesByAppIDs(api.db, memberIDs)
	if err != nil {
		return nil, fmt.Errorf("failed to total circle member balances: %w", err)
	}
	allocated := make(map[uint]int64, len(hubIDs))
	for _, m := range members {
		allocated[*m.ParentAppID] += balances[m.ID]
	}
	return allocated, nil
}

// GetCircleHubStats totals one circle_hub's activity for its dashboard.
//
// A circle hub had no stats at all before this: its page showed a table of
// member wallets and the generic AppUsage card, which walks every transaction
// the hub ever had, a page at a time, to render two numbers. Nothing said what
// had been allocated, who was spending it, or whether budgets were filling up.
func (api *api) GetCircleHubStats(appID uint) (*CircleHubStatsResponse, error) {
	var app db.App
	if err := api.db.First(&app, appID).Error; err != nil {
		return nil, fmt.Errorf("app not found: %w", err)
	}
	if app.Kind != db.AppKindCircleHub {
		return nil, fmt.Errorf("app is not a circle_hub")
	}

	stats, err := api.appsSvc.GetCircleHubStats(appID, time.Now())
	if err != nil {
		return nil, err
	}

	// Balances come from the canonical helper, as the cash totals do, so a
	// member's balance here and on the wallets list can never disagree.
	memberIDs := make([]uint, 0, len(stats.PerMember))
	for _, m := range stats.PerMember {
		memberIDs = append(memberIDs, m.WalletAppID)
	}
	balances, err := queries.GetIsolatedBalancesByAppIDs(api.db, memberIDs)
	if err != nil {
		return nil, fmt.Errorf("failed to total circle member balances: %w", err)
	}

	// Budget usage is read through the same helper the payment path enforces
	// with, so the figure shown beside a cap is the one that cap governs. One
	// query per member, which is bounded by circle size rather than by
	// traffic, and the alternative — reimplementing the period window here —
	// is how the displayed number drifts from the enforced one.
	var perms []db.AppPermission
	if len(memberIDs) > 0 {
		if err := api.db.Where("app_id IN ? AND scope = ?", memberIDs, constants.PAY_INVOICE_SCOPE).
			Find(&perms).Error; err != nil {
			return nil, fmt.Errorf("failed to load circle member budgets: %w", err)
		}
	}
	usedByMember := make(map[uint]int64, len(perms))
	for i := range perms {
		// GetBudgetUsageSat returns loki; every other amount here is mloki.
		usedByMember[perms[i].AppId] = int64(queries.GetBudgetUsageSat(api.db, &perms[i])) * 1000 //nolint:gosec // bounded by the app's own spend
	}

	members := make([]CircleMemberActivityResponse, 0, len(stats.PerMember))
	var allocated int64
	for _, m := range stats.PerMember {
		balance := balances[m.WalletAppID]
		allocated += balance
		members = append(members, CircleMemberActivityResponse{
			WalletAppID:     m.WalletAppID,
			Name:            m.Name,
			SpentMloki:      m.SpentMloki,
			BalanceMloki:    balance,
			MaxAmountMloki:  m.MaxAmountMloki,
			BudgetUsedMloki: usedByMember[m.WalletAppID],
		})
	}

	daily := make([]CircleHubDailyPointResponse, 0, len(stats.Daily))
	for _, p := range stats.Daily {
		daily = append(daily, CircleHubDailyPointResponse{
			Date:          p.Date.Format("2006-01-02"),
			SpentMloki:    p.SpentMloki,
			ReceivedMloki: p.ReceivedMloki,
		})
	}

	return &CircleHubStatsResponse{
		MembersCount:    stats.MembersCount,
		EligibleCount:   stats.EligibleCount,
		AllocatedMloki:  allocated,
		SpentMloki:      stats.SpentMloki,
		SpentCount:      stats.SpentCount,
		ReceivedMloki:   stats.ReceivedMloki,
		ReceivedCount:   stats.ReceivedCount,
		FeesEarnedMloki: stats.FeesEarnedMloki,
		Daily:           daily,
		PerMember:       members,
	}, nil
}
