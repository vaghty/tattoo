// Package businesspolicy models the proposed scheduling entitlement without
// touching storage or changing runtime authorization. Callers must construct
// its inputs from authenticated identity and current, server-verified facts.
// It is not a substitute for ownership, record-state or input validation.
package businesspolicy

import "time"

const Version = "scheduling-access-v1"

type Realm uint8

const (
	Public Realm = iota + 1
	Provider
	Customer
)

type BusinessType string

const (
	UnknownType BusinessType = ""
	Salon       BusinessType = "salon"
	Tattoo      BusinessType = "tattoo"
)

func (kind BusinessType) Valid() bool { return kind == Salon || kind == Tattoo }

type Action uint8

const (
	// The zero value and unrecognized actions are denied.
	StartRegistration Action = iota + 1
	ConfirmType
	ReadBootstrap
	ReadBillingOffers
	ReadBillingStatus
	StartCheckout
	ResumeCheckout
	RecoverAccess
	Support
	Logout

	ReadWorkspace
	WriteWorkspace
	PreviewBusiness
	PublishBusiness
	EditSalonServices
	EditTattooForm
	ReadPrivateFile
	SubscribeToWorkspace
	ProposeOffer

	ViewPublicInfo
	ViewPublicBooking
	CreateDirectBooking
	SubmitCustomRequest
	AcceptOffer
	ViewExistingRequest
	ViewExistingBooking
	CancelExistingBooking
)

type Actor struct {
	Realm    Realm
	ID       string
	Verified bool
}

type Business struct {
	ID, OwnerID        string
	Type               BusinessType
	Published          bool
	ActiveSalonService bool
	// PublishedForm means the current, immutable tattoo form satisfies all
	// publication requirements, including its mandatory image field.
	PublishedForm      bool
	SalonCustomEnabled bool
}

func (b Business) ready() bool {
	switch b.Type {
	case Salon:
		return b.ActiveSalonService
	case Tattoo:
		return b.PublishedForm
	default:
		return false
	}
}

// PaidTerm is narrowly scoped to a verified paid term for this business. The
// resolver must never populate VerifiedPaid from a trial, legacy 'effective'
// bit, pending payment, or unidentified grant. Legacy grant policy must be
// decided explicitly before any enforcement uses this package.
type PaidTerm struct {
	BusinessID       string
	StartsAt, EndsAt time.Time
	VerifiedPaid     bool
	Revoked          bool
}

func (t PaidTerm) activeAt(businessID string, now time.Time) bool {
	return t.VerifiedPaid && !t.Revoked && businessID != "" && t.BusinessID == businessID &&
		!now.IsZero() && !t.StartsAt.IsZero() && !t.EndsAt.IsZero() &&
		t.StartsAt.Before(t.EndsAt) && !now.Before(t.StartsAt) && now.Before(t.EndsAt)
}

// ExistingRecord holds the relationship loaded from the relevant command's
// existing booking or request. It must not be copied from the submitted body.
// Commands still enforce their record-state, ID, and revision preconditions.
type ExistingRecord struct {
	BusinessID string
	CustomerID string
}

type Input struct {
	Action   Action
	Actor    Actor
	Business Business
	PaidTerm PaidTerm
	Existing ExistingRecord
	// RequestedType is considered only for new registration or explicit legacy confirmation.
	RequestedType BusinessType
	// Now is server time at the operation boundary, not a UI clock or token.
	Now time.Time
}

type Reason string

const (
	Allowed                Reason = "allowed"
	Unsupported            Reason = "unsupported"
	AuthenticationRequired Reason = "authentication_required"
	ForeignBusiness        Reason = "foreign_business"
	BusinessRequired       Reason = "business_required"
	TypeRequired           Reason = "type_required"
	SubscriptionRequired   Reason = "subscription_required"
	NotReady               Reason = "not_ready"
	NotBookable            Reason = "not_bookable"
	ActionNotAvailable     Reason = "action_not_available"
)

type Decision struct {
	Allowed bool
	Reason  Reason
}

func decision(reason Reason) Decision {
	return Decision{Allowed: reason == Allowed, Reason: reason}
}

// Evaluate does not inspect the wall clock or perform I/O.
func Evaluate(in Input) Decision {
	switch in.Actor.Realm {
	case Public:
		return decision(evaluatePublic(in))
	case Provider, Customer:
		if !in.Actor.Verified || in.Actor.ID == "" {
			return decision(AuthenticationRequired)
		}
		if in.Actor.Realm == Provider {
			return decision(evaluateProvider(in))
		}
		return decision(evaluateCustomer(in))
	default:
		return decision(Unsupported)
	}
}

func evaluateProvider(in Input) Reason {
	b := in.Business
	if in.Action == StartRegistration {
		if b.ID != "" || b.OwnerID != "" {
			return Unsupported
		}
		if !in.RequestedType.Valid() {
			return TypeRequired
		}
		return Allowed
	}
	if b.ID != "" && b.OwnerID != in.Actor.ID {
		return ForeignBusiness
	}
	switch in.Action {
	// These actions grant no operational access.
	case ReadBootstrap, RecoverAccess, Support, Logout:
		return Allowed
	case ConfirmType, ReadBillingOffers, ReadBillingStatus, StartCheckout, ResumeCheckout,
		ReadWorkspace, WriteWorkspace, PreviewBusiness, PublishBusiness,
		EditSalonServices, EditTattooForm, ReadPrivateFile, SubscribeToWorkspace, ProposeOffer:
		if b.ID == "" {
			return BusinessRequired
		}
	default:
		return Unsupported
	}
	switch in.Action {
	case ConfirmType:
		switch {
		case b.Type == UnknownType && in.RequestedType.Valid():
			return Allowed
		case b.Type.Valid():
			return Unsupported
		default:
			return TypeRequired
		}
	// Status and resume are limited to an already-existing payment scoped to
	// the owner. Resume is not authorization to create a replacement charge.
	case ReadBillingStatus, ResumeCheckout:
		return Allowed
	}
	if !b.Type.Valid() {
		return TypeRequired
	}
	if in.Action == ReadBillingOffers || in.Action == StartCheckout {
		// Sales controls, offer validation and payment scoping live in billing.
		return Allowed
	}
	if !in.PaidTerm.activeAt(b.ID, in.Now) {
		return SubscriptionRequired
	}
	switch in.Action {
	case ReadWorkspace, WriteWorkspace, PreviewBusiness, ReadPrivateFile, SubscribeToWorkspace:
		return Allowed
	case PublishBusiness:
		if !b.ready() {
			return NotReady
		}
	case EditSalonServices:
		if b.Type != Salon {
			return ActionNotAvailable
		}
	case EditTattooForm:
		if b.Type != Tattoo {
			return ActionNotAvailable
		}
	case ProposeOffer:
		if !in.matchesExisting() {
			return ForeignBusiness
		}
		if !b.Published || !b.ready() {
			return NotReady
		}
	default:
		return Unsupported
	}
	return Allowed
}

func (in Input) matchesExisting() bool {
	return in.Business.ID != "" && in.Existing.BusinessID == in.Business.ID &&
		in.Existing.CustomerID != "" &&
		(in.Actor.Realm == Provider || in.Existing.CustomerID == in.Actor.ID)
}

func (in Input) bookable() bool {
	return in.Business.Published && in.Business.ready() &&
		in.PaidTerm.activeAt(in.Business.ID, in.Now)
}

func evaluatePublic(in Input) Reason {
	if in.Actor.ID != "" || in.Actor.Verified {
		return Unsupported
	}
	switch in.Action {
	case ViewPublicInfo:
		if in.Business.ID != "" && in.Business.Published && in.Business.Type.Valid() {
			return Allowed
		}
	case ViewPublicBooking:
		if in.bookable() {
			return Allowed
		}
	default:
		return Unsupported
	}
	// Do not expose the entitlement or readiness reason to public callers.
	return NotBookable
}

func evaluateCustomer(in Input) Reason {
	switch in.Action {
	case RecoverAccess, Support, Logout:
		return Allowed
	case ViewExistingRequest, ViewExistingBooking, CancelExistingBooking, AcceptOffer:
		if !in.matchesExisting() {
			return ForeignBusiness
		}
		if in.Action != AcceptOffer {
			// Customer rights do not disappear when an owner loses access.
			return Allowed
		}
	case ViewPublicInfo, ViewPublicBooking:
		in.Actor = Actor{Realm: Public}
		return evaluatePublic(in)
	case CreateDirectBooking, SubmitCustomRequest:
		// New intake requires current publication and entitlement.
	default:
		return Unsupported
	}
	if !in.bookable() {
		return NotBookable
	}
	switch in.Action {
	case CreateDirectBooking:
		if in.Business.Type != Salon {
			return ActionNotAvailable
		}
	case SubmitCustomRequest:
		if in.Business.Type == Salon && !in.Business.SalonCustomEnabled {
			return ActionNotAvailable
		}
	}
	// The salon toggle is admission-only. Existing valid requests can finish.
	return Allowed
}
