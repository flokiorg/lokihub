package api

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/flokiorg/lokihub/db"
	"github.com/flokiorg/lokihub/tests"
)

// The circle dashboard's headline figures were asserted nowhere in the repo.
//
// AllocatedMloki and each member's balance are computed in the api layer,
// from the same helper every other balance on the node uses, and the cash
// side has an equivalent test. This is the circle side's.
func TestGetCircleHubStats_AllocatedIsTheSumOfMemberBalances(t *testing.T) {
	svc, err := tests.CreateTestService(t)
	require.NoError(t, err)
	defer svc.Remove()

	hub := newCircleHubForAPI(t, svc, db.CirclePolicyAllowlist)
	alice := newCircleMemberForAPI(t, svc, hub.ID, "alice", 500)
	bob := newCircleMemberForAPI(t, svc, hub.ID, "bob", 0)
	idle := newCircleMemberForAPI(t, svc, hub.ID, "idle", 100)

	fundApp(t, svc, alice.ID, 60_000)
	fundApp(t, svc, bob.ID, 40_000)
	// idle is funded with nothing on purpose.

	stats, err := newTestAPI(svc).GetCircleHubStats(hub.ID)
	require.NoError(t, err)

	assert.EqualValues(t, 3, stats.MembersCount)
	assert.EqualValues(t, 100_000, stats.AllocatedMloki,
		"allocated is what members are holding between them")

	byID := map[uint]int64{}
	for _, m := range stats.PerMember {
		byID[m.WalletAppID] = m.BalanceMloki
	}
	assert.EqualValues(t, 60_000, byID[alice.ID])
	assert.EqualValues(t, 40_000, byID[bob.ID])
	assert.EqualValues(t, 0, byID[idle.ID],
		"a member holding nothing still appears, or the breakdown makes them look removed")

	var summed int64
	for _, m := range stats.PerMember {
		summed += m.BalanceMloki
	}
	assert.Equal(t, stats.AllocatedMloki, summed,
		"the per-member split must sum back to the headline figure above it")
}

// A member's cap comes from its pay_invoice permission and is stored in loki
// while every amount beside it is mloki. The scaling happens once, server
// side; an uncapped member reports 0 rather than a fabricated cap.
func TestGetCircleHubStats_MemberCapIsScaledOnceAndZeroMeansUncapped(t *testing.T) {
	svc, err := tests.CreateTestService(t)
	require.NoError(t, err)
	defer svc.Remove()

	hub := newCircleHubForAPI(t, svc, db.CirclePolicyAllowlist)
	capped := newCircleMemberForAPI(t, svc, hub.ID, "capped", 500)
	uncapped := newCircleMemberForAPI(t, svc, hub.ID, "uncapped", 0)

	stats, err := newTestAPI(svc).GetCircleHubStats(hub.ID)
	require.NoError(t, err)

	byID := map[uint]int64{}
	for _, m := range stats.PerMember {
		byID[m.WalletAppID] = m.MaxAmountMloki
	}
	assert.EqualValues(t, 500_000, byID[capped.ID], "500 loki is 500,000 mloki")
	assert.EqualValues(t, 0, byID[uncapped.ID], "0 means no cap, not a cap of nothing")
}

// A follow_set circle cannot report how many pubkeys are eligible here: its
// members come from a set on relays, which this stats query does not read.
// Null is the honest answer; zero would read as "nobody".
func TestGetCircleHubStats_EligibleCountIsNullForFollowSetPolicy(t *testing.T) {
	svc, err := tests.CreateTestService(t)
	require.NoError(t, err)
	defer svc.Remove()

	followSet := newCircleHubForAPI(t, svc, db.CirclePolicyFollowSet)
	stats, err := newTestAPI(svc).GetCircleHubStats(followSet.ID)
	require.NoError(t, err)
	assert.Nil(t, stats.EligibleCount)

	allowlist := newCircleHubForAPI(t, svc, db.CirclePolicyAllowlist)
	allowStats, err := newTestAPI(svc).GetCircleHubStats(allowlist.ID)
	require.NoError(t, err)
	require.NotNil(t, allowStats.EligibleCount)
	assert.EqualValues(t, 0, *allowStats.EligibleCount,
		"an empty allowlist is a known zero, which is a different fact from unknown")
}

// The endpoint refuses an app that is not a circle hub, rather than returning
// empty figures that would read as a circle with nothing in it.
func TestGetCircleHubStats_RejectsNonCircleHub(t *testing.T) {
	svc, err := tests.CreateTestService(t)
	require.NoError(t, err)
	defer svc.Remove()

	cashHub := tests.CreateCashHub(t, svc, 10_000, 3600)
	_, err = newTestAPI(svc).GetCircleHubStats(cashHub.ID)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "circle_hub")
}

// The circle list reports what members hold, as the circle's own page does: a
// circle's balance alone is only the hub's free funds, so a circle whose money
// is all with its members used to be listed as holding nothing.
func TestListApps_CircleCarriesItsMembersBalances(t *testing.T) {
	svc, err := tests.CreateTestService(t)
	require.NoError(t, err)
	defer svc.Remove()

	hub := newCircleHubForAPI(t, svc, db.CirclePolicyAllowlist)
	empty := newCircleHubForAPI(t, svc, db.CirclePolicyAllowlist)
	fundApp(t, svc, hub.ID, 5_000)
	fundApp(t, svc, newCircleMemberForAPI(t, svc, hub.ID, "alice", 500).ID, 60_000)
	fundApp(t, svc, newCircleMemberForAPI(t, svc, hub.ID, "bob", 500).ID, 40_000)

	theAPI := newTestAPI(svc)
	list, err := theAPI.ListApps(0, 0, ListAppsFilters{}, "")
	require.NoError(t, err)
	byID := map[uint]App{}
	for _, a := range list.Apps {
		byID[a.ID] = a
	}
	require.NotNil(t, byID[hub.ID].CircleAllocatedMloki)
	assert.EqualValues(t, 100_000, *byID[hub.ID].CircleAllocatedMloki)
	assert.EqualValues(t, 5_000, byID[hub.ID].Balance, "the balance stays the hub's own free funds")
	require.NotNil(t, byID[empty.ID].CircleAllocatedMloki)
	assert.Zero(t, *byID[empty.ID].CircleAllocatedMloki)

	one := theAPI.GetApp(t.Context(), hub)
	require.NotNil(t, one.CircleAllocatedMloki)
	assert.EqualValues(t, 100_000, *one.CircleAllocatedMloki)
}

// The circle list says whether each circle takes new members, as its own page
// does: without it no circle was ever shown or counted as accepting.
func TestListApps_CircleCarriesItsLifecycle(t *testing.T) {
	svc, err := tests.CreateTestService(t)
	require.NoError(t, err)
	defer svc.Remove()

	open := newCircleHubForAPI(t, svc, db.CirclePolicyAllowlist)
	closed := newCircleHubForAPI(t, svc, db.CirclePolicyAllowlist)
	theAPI := newTestAPI(svc)
	require.NoError(t, theAPI.SetCircleAccepting(closed, false))
	tornDownAt := int64(1_700_000_000)
	tornDown := newCircleHubForAPI(t, svc, db.CirclePolicyAllowlist)
	require.NoError(t, svc.DB.Model(&db.CircleHubConfig{}).Where("app_id = ?", tornDown.ID).
		Update("teardown_requested_at", tornDownAt).Error)

	list, err := theAPI.ListApps(0, 0, ListAppsFilters{}, "")
	require.NoError(t, err)
	byID := map[uint]App{}
	for _, a := range list.Apps {
		byID[a.ID] = a
	}
	require.NotNil(t, byID[open.ID].CircleAccepting)
	assert.True(t, *byID[open.ID].CircleAccepting)
	assert.Nil(t, byID[open.ID].CircleTeardownRequestedAt)
	require.NotNil(t, byID[closed.ID].CircleAccepting)
	assert.False(t, *byID[closed.ID].CircleAccepting)
	require.NotNil(t, byID[tornDown.ID].CircleTeardownRequestedAt)
	assert.Equal(t, tornDownAt, *byID[tornDown.ID].CircleTeardownRequestedAt)
}
