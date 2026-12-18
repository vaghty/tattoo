package businesspolicy

import (
	"testing"
	"time"
)

func TestDecisionMatrix(t *testing.T) {
	now := time.Date(2026, 12, 18, 8, 0, 0, 0, time.UTC)
	base := Input{
		RequestedType: Salon,
		Now:           now,
		Actor:         Actor{Realm: Provider, ID: "owner", Verified: true},
		Business:      Business{ID: "business", OwnerID: "owner", Type: Salon, Published: true, ActiveSalonService: true},
		PaidTerm:      PaidTerm{BusinessID: "business", StartsAt: now, EndsAt: now.Add(time.Hour), VerifiedPaid: true},
	}
	type trial struct {
		name   string
		action Action
		change func(*Input)
		want   Reason
	}
	tests := []trial{
		{"unassigned action is denied", Action(255), nil, Unsupported},
		{"unassigned realm is denied", Support, func(i *Input) { i.Actor.Realm = Realm(255) }, Unsupported},
		{"unverified provider cannot read", ReadWorkspace, func(i *Input) { i.Actor.Verified = false }, AuthenticationRequired},
		{"unverified provider cannot enroll", StartRegistration, func(i *Input) { i.Actor.Verified = false; i.Business = Business{} }, AuthenticationRequired},
		{"verified provider enrolls without a business", StartRegistration, func(i *Input) { i.Business = Business{} }, Allowed},
		{"registration requires explicit type", StartRegistration, func(i *Input) { i.Business = Business{}; i.RequestedType = UnknownType }, TypeRequired},
		{"registration rejects invented type", StartRegistration, func(i *Input) { i.Business = Business{}; i.RequestedType = BusinessType("barber") }, TypeRequired},
		{"registration accepts tattoo", StartRegistration, func(i *Input) { i.Business = Business{}; i.RequestedType = Tattoo }, Allowed},
		{"verified existing owner does not create second business", StartRegistration, nil, Unsupported},
		{"legacy untyped owner can choose type", ConfirmType, func(i *Input) { i.Business.Type = UnknownType }, Allowed},
		{"legacy type confirmation rejects empty selection", ConfirmType, func(i *Input) { i.Business.Type = UnknownType; i.RequestedType = UnknownType }, TypeRequired},
		{"invalid persisted type cannot be overwritten by ordinary confirm", ConfirmType, func(i *Input) { i.Business.Type = BusinessType("saloon") }, TypeRequired},
		{"existing type is immutable in registration", ConfirmType, nil, Unsupported},
		{"legacy untyped owner cannot operate despite paid evidence", ReadWorkspace, func(i *Input) { i.Business.Type = UnknownType }, TypeRequired},
		{"unknown typed business cannot operate", ReadWorkspace, func(i *Input) { i.Business.Type = BusinessType("saloon") }, TypeRequired},
		{"empty server time cannot authorize paid operations", ReadWorkspace, func(i *Input) { i.Now = time.Time{} }, SubscriptionRequired},
		{"no business cannot enter checkout", StartCheckout, func(i *Input) { i.Business = Business{} }, BusinessRequired},
		{"untyped owner cannot enter checkout", StartCheckout, func(i *Input) { i.Business.Type = UnknownType }, TypeRequired},
		{"untyped owner can recover", RecoverAccess, func(i *Input) { i.Business.Type = UnknownType }, Allowed},
		{"untyped owner can check existing billing status", ReadBillingStatus, func(i *Input) { i.Business.Type = UnknownType }, Allowed},
		{"untyped owner can recover an existing checkout", ResumeCheckout, func(i *Input) { i.Business.Type = UnknownType; i.PaidTerm = PaidTerm{} }, Allowed},
		{"unpaid owner can read offers", ReadBillingOffers, func(i *Input) { i.PaidTerm = PaidTerm{} }, Allowed},
		{"unpaid owner can enter checkout", StartCheckout, func(i *Input) { i.PaidTerm = PaidTerm{} }, Allowed},
		{"unpaid owner can read billing status", ReadBillingStatus, func(i *Input) { i.PaidTerm = PaidTerm{} }, Allowed},
		{"unpaid owner can recover", RecoverAccess, func(i *Input) { i.PaidTerm = PaidTerm{} }, Allowed},
		{"unpaid owner can contact support", Support, func(i *Input) { i.PaidTerm = PaidTerm{} }, Allowed},
		{"unpaid owner can log out", Logout, func(i *Input) { i.PaidTerm = PaidTerm{} }, Allowed},
		{"unpaid owner cannot read operational data", ReadWorkspace, func(i *Input) { i.PaidTerm = PaidTerm{} }, SubscriptionRequired},
		{"paid term at exact start is valid", ReadWorkspace, nil, Allowed},
		{"paid term at exact expiry is invalid", ReadWorkspace, func(i *Input) { i.Now = i.PaidTerm.EndsAt }, SubscriptionRequired},
		{"current clock before term start", ReadWorkspace, func(i *Input) { i.Now = i.PaidTerm.StartsAt.Add(-time.Nanosecond) }, SubscriptionRequired},
		{"invalid term window", ReadWorkspace, func(i *Input) { i.PaidTerm.EndsAt = i.PaidTerm.StartsAt }, SubscriptionRequired},
		{"empty term start is invalid", ReadWorkspace, func(i *Input) { i.PaidTerm.StartsAt = time.Time{} }, SubscriptionRequired},
		{"other business term cannot unlock current business", ReadWorkspace, func(i *Input) { i.PaidTerm.BusinessID = "other" }, SubscriptionRequired},
		{"unverified paid evidence cannot unlock operations", ReadPrivateFile, func(i *Input) { i.PaidTerm.VerifiedPaid = false }, SubscriptionRequired},
		{"revoked verified term cannot unlock operations", SubscribeToWorkspace, func(i *Input) { i.PaidTerm.Revoked = true }, SubscriptionRequired},
		{"unpaid owner cannot publish", PublishBusiness, func(i *Input) { i.PaidTerm = PaidTerm{} }, SubscriptionRequired},
		{"owner cannot read foreign billing", ReadBillingStatus, func(i *Input) { i.Actor.ID = "other" }, ForeignBusiness},
		{"owner cannot open foreign workspace", ReadWorkspace, func(i *Input) { i.Actor.ID = "other" }, ForeignBusiness},
		{"paid incomplete salon can setup catalogue", EditSalonServices, func(i *Input) { i.Business.Published = false; i.Business.ActiveSalonService = false }, Allowed},
		{"paid incomplete salon can preview", PreviewBusiness, func(i *Input) { i.Business.Published = false; i.Business.ActiveSalonService = false }, Allowed},
		{"salon cannot publish with no service", PublishBusiness, func(i *Input) { i.Business.ActiveSalonService = false }, NotReady},
		{"ready salon may publish", PublishBusiness, func(i *Input) { i.Business.Published = false }, Allowed},
		{"salon cannot edit tattoo form", EditTattooForm, nil, ActionNotAvailable},
		{"tattoo cannot edit salon catalogue", EditSalonServices, func(i *Input) { i.Business.Type = Tattoo }, ActionNotAvailable},
		{"paid incomplete tattoo can edit form", EditTattooForm, func(i *Input) { i.Business.Type = Tattoo; i.Business.Published = false }, Allowed},
		{"tattoo cannot publish without form", PublishBusiness, func(i *Input) { i.Business.Type = Tattoo; i.Business.PublishedForm = false }, NotReady},
		{"tattoo ready form can publish", PublishBusiness, func(i *Input) {
			i.Business.Type = Tattoo
			i.Business.PublishedForm = true
			i.Business.Published = false
		}, Allowed},
		{"paid unpublished business cannot take new bookings", CreateDirectBooking, func(i *Input) { i.Actor = customer(); i.Business.Published = false }, NotBookable},
		{"customer can direct book ready salon", CreateDirectBooking, func(i *Input) { i.Actor = customer() }, Allowed},
		{"customer cannot direct book tattoo", CreateDirectBooking, func(i *Input) { i.Actor = customer(); i.Business.Type = Tattoo; i.Business.PublishedForm = true }, ActionNotAvailable},
		{"salon custom off refuses new intake", SubmitCustomRequest, func(i *Input) { i.Actor = customer() }, ActionNotAvailable},
		{"salon custom on permits new intake", SubmitCustomRequest, func(i *Input) { i.Actor = customer(); i.Business.SalonCustomEnabled = true }, Allowed},
		{"switch off does not end existing customer offer", AcceptOffer, func(i *Input) { i.Actor = customer(); i.Existing = existing() }, Allowed},
		{"switch off does not prevent provider replying to existing custom request", ProposeOffer, func(i *Input) { i.Existing = existing() }, Allowed},
		{"forged or foreign existing offer is denied", AcceptOffer, func(i *Input) { i.Actor = customer(); i.Existing = existing(); i.Existing.CustomerID = "other" }, ForeignBusiness},
		{"known offer with missing customer association is denied", ProposeOffer, func(i *Input) { i.Existing = existing(); i.Existing.CustomerID = "" }, ForeignBusiness},
		{"customer cannot create offer", ProposeOffer, func(i *Input) { i.Actor = customer(); i.Existing = existing() }, Unsupported},
		{"customer cannot accept offer after business lapse", AcceptOffer, func(i *Input) { i.Actor = customer(); i.Existing = existing(); i.Now = i.PaidTerm.EndsAt }, NotBookable},
		{"owner cannot propose after business lapse", ProposeOffer, func(i *Input) { i.Existing = existing(); i.Now = i.PaidTerm.EndsAt }, SubscriptionRequired},
		{"customer keeps own past booking read after business lapse", ViewExistingBooking, func(i *Input) { i.Actor = customer(); i.Existing = existing(); i.Now = i.PaidTerm.EndsAt }, Allowed},
		{"customer keeps own past booking cancellation after business lapse", CancelExistingBooking, func(i *Input) { i.Actor = customer(); i.Existing = existing(); i.Now = i.PaidTerm.EndsAt }, Allowed},
		{"customer can read own past request on unavailable business", ViewExistingRequest, func(i *Input) {
			i.Actor = customer()
			i.Existing = existing()
			i.Business.Type = UnknownType
			i.Business.Published = false
		}, Allowed},
		{"consumer cannot open owner's private file capability", ReadPrivateFile, func(i *Input) { i.Actor = customer(); i.Existing = existing() }, Unsupported},
		{"existing booking scope still checked on lapse", ViewExistingBooking, func(i *Input) {
			i.Actor = customer()
			i.Existing = existing()
			i.Existing.BusinessID = "other"
			i.Now = i.PaidTerm.EndsAt
		}, ForeignBusiness},
		{"studio intake uses valid published form, not salon toggle", SubmitCustomRequest, func(i *Input) { i.Actor = customer(); i.Business.Type = Tattoo; i.Business.PublishedForm = true }, Allowed},
		{"studio intake without valid published form is unavailable", SubmitCustomRequest, func(i *Input) { i.Actor = customer(); i.Business.Type = Tattoo; i.Business.PublishedForm = false }, NotBookable},
		{"public info remains available after lapse", ViewPublicInfo, func(i *Input) { i.Actor = Actor{Realm: Public}; i.Now = i.PaidTerm.EndsAt }, Allowed},
		{"public booking availability unavailable after lapse", ViewPublicBooking, func(i *Input) { i.Actor = Actor{Realm: Public}; i.Now = i.PaidTerm.EndsAt }, NotBookable},
		{"unverified customer cannot submit booking", CreateDirectBooking, func(i *Input) { i.Actor = Actor{Realm: Customer, ID: "client"} }, AuthenticationRequired},
		{"anonymous cannot view existing customer booking", ViewExistingBooking, func(i *Input) { i.Actor = Actor{Realm: Public}; i.Existing = existing() }, Unsupported},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			in := base
			in.Action = tc.action
			if tc.change != nil {
				tc.change(&in)
			}
			got := Evaluate(in)
			if got.Reason != tc.want || got.Allowed != (tc.want == Allowed) {
				t.Fatalf("got %+v, want %s", got, tc.want)
			}
		})
	}
}

func customer() Actor          { return Actor{Realm: Customer, ID: "client", Verified: true} }
func existing() ExistingRecord { return ExistingRecord{BusinessID: "business", CustomerID: "client"} }
