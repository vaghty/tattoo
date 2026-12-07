package money

import "strings"

type exactCaptureDisposition uint8

const (
	exactCaptureWait exactCaptureDisposition = iota
	exactCaptureApply
	exactCaptureReview
	exactCaptureReplay
)

// exactGatewayIntent is the transactionally reloaded authorization for
// one submitted payment. The future worker must match its durable ID/token
// to the result of server-to-server verification, not a browser return.
type exactGatewayIntent struct {
	version, amount  int64
	appliedReference string
}

// decideExactGatewayCapture is a pure preflight, not a paid receipt or a
// journal write. In snapshot.pending the worker must exclude this intent but
// include other unresolved attempts. It must also recheck the owned booking,
// provider, token and globally unique external reference under lock.
func decideExactGatewayCapture(intent exactGatewayIntent, snapshot exactSettlementSnapshot, verified Capture) exactCaptureDisposition {
	if verified.State != "paid" {
		return exactCaptureWait
	}
	if !validExactPaidCapture(intent, verified) {
		return exactCaptureReview
	}
	if intent.appliedReference != "" {
		if verified.Reference != intent.appliedReference {
			return exactCaptureReview
		}
		return exactCaptureReplay
	}

	offer, err := completedSettlementOffer(snapshot, exactSettlementAvailability{})
	if err != nil || intent.version != snapshot.version || offer.due != intent.amount {
		// Funds may already have moved at the provider. Do not ignore the
		// verified event, apply part of it, or create spendable wallet credit.
		return exactCaptureReview
	}
	return exactCaptureApply
}

// validExactPaidCapture is distinct from authorization to apply the capture.
// Review evidence must also bind valid exact server proof, not a local redirect.
func validExactPaidCapture(intent exactGatewayIntent, proof Capture) bool {
	return proof.State == "paid" && intent.version >= 1 && intent.amount >= 1000 &&
		intent.amount <= MaxAmount && intent.amount%10 == 0 && proof.Amount == intent.amount &&
		proof.Surplus == 0 && proof.Fee >= 0 && proof.Fee <= MaxAmount &&
		len(proof.Reference) >= 1 && len(proof.Reference) <= 160 &&
		strings.TrimSpace(proof.Reference) == proof.Reference
}
