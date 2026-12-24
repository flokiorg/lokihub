package manager

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/flokiorg/lokihub/internal/decodepay"
	"github.com/flokiorg/lokihub/lsps/common"
	"github.com/flokiorg/lokihub/lsps/lsps1"
	"github.com/flokiorg/lokihub/lsps/persist"
	"github.com/flokiorg/lokihub/tests"
)

// TestVerifyOrderInvoice (pentest C F3): the order invoice must charge exactly
// the quoted total and pay the LSP's own node.
func TestVerifyOrderInvoice(t *testing.T) {
	inv, _ := tests.SignedInvoice(21_000_000, time.Now(), time.Hour) // 21,000 loki
	d, err := decodepay.Decode(inv)
	if err != nil {
		t.Fatal(err)
	}
	if err := VerifyOrderInvoice(inv, 21_000, d.Payee); err != nil {
		t.Errorf("matching invoice refused: %v", err)
	}
	if err := VerifyOrderInvoice(inv, 21_000, d.Payee+"@127.0.0.1:9735"); err != nil {
		t.Errorf("pubkey@host form refused: %v", err)
	}
	if err := VerifyOrderInvoice(inv, 1_000, d.Payee); !errors.Is(err, ErrInvoiceMismatch) {
		t.Errorf("over-billing invoice accepted: %v", err)
	}
	other := "02" + strings.Repeat("11", 32)
	if err := VerifyOrderInvoice(inv, 21_000, other); !errors.Is(err, ErrInvoiceMismatch) {
		t.Errorf("invoice paying another node accepted: %v", err)
	}
	if err := VerifyOrderInvoice("lnbcrt1garbage", 21_000, d.Payee); !errors.Is(err, ErrInvoiceMismatch) {
		t.Errorf("garbage invoice accepted: %v", err)
	}
}

// An order whose invoice bills more than it quoted is refused before it is
// stored: a stored order offers its invoice for payment in the order history.
func TestCreateLSPS1Order_StoresNoMismatchedInvoice(t *testing.T) {
	invoice, _ := tests.SignedInvoice(21_000_000, time.Now(), time.Hour) // 21,000 loki
	d, err := decodepay.Decode(invoice)
	require.NoError(t, err)

	for name, c := range map[string]struct {
		quoted uint64
		stored bool
	}{
		"matching":     {quoted: 21_000, stored: true},
		"over-billing": {quoted: 1_000},
	} {
		t.Run(name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
			defer cancel()
			m, ln, db := gateManager(t, func(l *persist.LSP) {
				l.Pubkey, l.NodeKey = d.Payee, common.NodeKeyOf(d.Payee)
			})
			require.NoError(t, db.AutoMigrate(&persist.LSPS1Order{}))
			go m.processInternalEvents(ctx)
			go func() { // the LSP
				for ctx.Err() == nil {
					ln.mu.Lock()
					msgs := ln.sentMsgs
					ln.sentMsgs = nil
					ln.mu.Unlock()
					for _, msg := range msgs {
						var req struct {
							ID string `json:"id"`
						}
						_ = json.Unmarshal(msg.Data, &req)
						raw, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": req.ID, "result": lsps1.CreateOrderResponse{
							OrderID: "order-1", OrderState: "CREATED",
							Payment: lsps1.PaymentInfo{Bolt11: &lsps1.Bolt11PaymentInfo{Invoice: invoice, OrderTotalLoki: c.quoted}},
						}})
						_ = m.lsps1Client.HandleMessage(msg.PeerPubkey, raw)
					}
					time.Sleep(5 * time.Millisecond)
				}
			}()

			_, err := m.CreateLSPS1Order(ctx, d.Payee, lsps1.OrderParams{LspBalanceLoki: 100_000}, nil, nil)
			orders, listErr := m.cfg.LSPManager.ListAllOrders()
			require.NoError(t, listErr)
			if c.stored {
				require.NoError(t, err)
				assert.Len(t, orders, 1)
				return
			}
			assert.ErrorIs(t, err, ErrInvoiceMismatch)
			assert.Empty(t, orders, "nothing to pay from the order history")
		})
	}
}
