package api

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/flokiorg/lokihub/internal/decodepay"
	"github.com/flokiorg/lokihub/lnclient"
	"github.com/flokiorg/lokihub/lsps/lsps1"
	"github.com/flokiorg/lokihub/lsps/manager"
	"github.com/flokiorg/lokihub/service"
	"github.com/flokiorg/lokihub/tests"
)

// orderLSP is a node whose only peer is an LSP answering every LSPS message
// with order.
type orderLSP struct {
	lnclient.LNClient
	order lsps1.CreateOrderResponse
	msgs  chan lnclient.CustomMessage
}

func (l *orderLSP) SendCustomMessage(_ context.Context, peer string, msgType uint32, data []byte) error {
	var req struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(data, &req)
	raw, err := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": req.ID, "result": l.order})
	l.msgs <- lnclient.CustomMessage{PeerPubkey: peer, Type: msgType, Data: raw}
	return err
}

func (l *orderLSP) SubscribeCustomMessages(context.Context) (<-chan lnclient.CustomMessage, <-chan error, error) {
	return l.msgs, make(chan error), nil
}

func (l *orderLSP) SubscribeChannelAcceptor(context.Context) (<-chan lnclient.ChannelAcceptRequest, func(string, bool, bool) error, error) {
	return make(chan lnclient.ChannelAcceptRequest), nil, nil
}

type liquidityService struct {
	service.Service
	lm *manager.LiquidityManager
}

func (s *liquidityService) GetLiquidityManager() *manager.LiquidityManager { return s.lm }

// A status poll hands out the order's invoice only while it matches the quote
// and pays the LSP; the state is reported either way, so polling goes on.
func TestLSPS1GetOrder_WithholdsAMismatchedInvoice(t *testing.T) {
	invoice, _ := tests.SignedInvoice(21_000_000, time.Now(), time.Hour) // 21,000 loki
	d, err := decodepay.Decode(invoice)
	require.NoError(t, err)

	for quoted, want := range map[uint64]string{21_000: invoice, 1_000: ""} {
		svc, err := tests.CreateTestService(t)
		require.NoError(t, err)
		defer svc.Remove()
		ln := &orderLSP{msgs: make(chan lnclient.CustomMessage, 1), order: lsps1.CreateOrderResponse{
			OrderID: "order-1", OrderState: "CREATED",
			Payment: lsps1.PaymentInfo{Bolt11: &lsps1.Bolt11PaymentInfo{Invoice: invoice, OrderTotalLoki: quoted}},
		}}
		lm, err := manager.NewLiquidityManager(&manager.ManagerConfig{LNClient: ln, LSPManager: manager.NewLSPManager(svc.DB)})
		require.NoError(t, err)
		require.NoError(t, lm.Start(t.Context()))

		theAPI := &api{svc: &liquidityService{lm: lm}}
		res, err := theAPI.LSPS1GetOrder(t.Context(), &LSPS1GetOrderRequest{LSPPubkey: d.Payee, OrderID: "order-1"})
		require.NoError(t, err)
		order := res.(map[string]interface{})
		assert.Equal(t, want, order["payment_invoice"], "quoted %d loki", quoted)
		assert.Equal(t, "CREATED", order["state"])
	}
}
