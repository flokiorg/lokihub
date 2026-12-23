package manager

import (
	"errors"
	"fmt"
	"math"
	"strings"

	"github.com/flokiorg/lokihub/internal/decodepay"
)

// ErrInvoiceMismatch: the LSP's payment invoice does not match its quote.
var ErrInvoiceMismatch = errors.New("the LSP's invoice does not match its quoted order total or is not payable to the LSP itself — order refused")

// VerifyOrderInvoice checks that an LSPS1 order invoice charges exactly the
// quoted order total and pays the LSP's own node, so a malicious or spoofed
// LSP cannot quote a small price and bill a different amount or redirect the
// payment elsewhere (pentest C F3).
func VerifyOrderInvoice(invoice string, orderTotalLoki uint64, lspPubkey string) error {
	inv, err := decodepay.Decode(strings.TrimSpace(invoice))
	if err != nil {
		return fmt.Errorf("%w: %v", ErrInvoiceMismatch, err)
	}
	if orderTotalLoki > math.MaxUint64/1000 || inv.AmountMloki < 0 || uint64(inv.AmountMloki) != orderTotalLoki*1000 {
		return fmt.Errorf("%w (invoice %d mloki, quoted %d loki)", ErrInvoiceMismatch, inv.AmountMloki, orderTotalLoki)
	}
	want := strings.ToLower(strings.SplitN(strings.TrimSpace(lspPubkey), "@", 2)[0])
	if !strings.EqualFold(inv.Payee, want) {
		return fmt.Errorf("%w (invoice pays %s, not the LSP)", ErrInvoiceMismatch, inv.Payee)
	}
	return nil
}
