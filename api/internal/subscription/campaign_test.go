package subscription

import (
	"errors"
	"testing"
	"time"
)

func TestCampaignGrantRequiresPrepaymentDisclosureAndPolicy(t *testing.T) {
	at := time.Date(2026, 11, 14, 12, 30, 0, 0, time.UTC)
	policy := PolicyGates{MonthActivation: true, Refund: true, Campaign: true}
	campaign := CampaignSnapshot{ID: "launch", TermsVersion: "terms-v1", Cohort: "pilot", StartsAt: at.Add(-time.Hour), EndsAt: at.Add(time.Hour), QuotedAt: at}
	plain, err := NewPurchase("sub-a", "business-a", 7, "basic-3m", true, policy)
	if err != nil || plain.GrantedBonusMonths != 0 || plain.Campaign != (CampaignSnapshot{}) {
		t.Fatalf("ordinary constructor granted a potential bonus: %+v, %v", plain, err)
	}
	quoted, err := NewCampaignPurchase("sub-a", "business-a", 7, "basic-3m", true, policy, true, campaign)
	if err != nil || quoted.GrantedBonusMonths != 3 || quoted.Campaign != campaign {
		t.Fatalf("approved quote failed to freeze disclosure: %+v, %v", quoted, err)
	}
	beforeDisclosure := captureFor(quoted)
	beforeDisclosure.PaidAt = campaign.QuotedAt.Add(-time.Nanosecond)
	if _, _, err := quoted.ConfirmCapture(beforeDisclosure); !errors.Is(err, ErrCapture) {
		t.Fatalf("campaign added after payment evidence: %v", err)
	}
	paid, _, err := quoted.ConfirmCapture(captureFor(quoted))
	if err != nil || paid.Campaign != campaign || paid.GrantedBonusMonths != 3 {
		t.Fatalf("capture changed prepayment campaign terms: %+v, %v", paid, err)
	}
	lateCapture := captureFor(quoted)
	lateCapture.PaidAt = campaign.EndsAt.Add(time.Hour)
	latePaid, _, err := quoted.ConfirmCapture(lateCapture)
	if err != nil || latePaid.GrantedBonusMonths != quoted.GrantedBonusMonths || latePaid.Campaign != campaign {
		t.Fatalf("recovery erased frozen disclosure after campaign window closed: %+v, %v", latePaid, err)
	}
	retroactive := paid
	retroactive.PaidAt = campaign.QuotedAt.Add(-time.Nanosecond)
	if _, err := retroactive.DecideBenefits(Qualification{FirstVerifiedBasicPurchase: true}, policy); !errors.Is(err, ErrPurchase) {
		t.Fatalf("persisted retroactive campaign snapshot issued benefit: %v", err)
	}
	withoutCampaign := policy
	withoutCampaign.Campaign = false
	if _, err := NewCampaignPurchase("sub-a", "business-a", 7, "basic-3m", true, withoutCampaign, true, campaign); !errors.Is(err, ErrPolicyPending) {
		t.Fatalf("campaign gate defaulted on: %v", err)
	}
	if _, err := NewCampaignPurchase("sub-a", "business-a", 7, "basic-3m", true, policy, false, campaign); !errors.Is(err, ErrQualification) {
		t.Fatalf("repeat purchase promised a first bonus: %v", err)
	}
	for _, mutate := range []func(*CampaignSnapshot){
		func(c *CampaignSnapshot) { c.ID = "" },
		func(c *CampaignSnapshot) { c.TermsVersion = "" },
		func(c *CampaignSnapshot) { c.Cohort = "" },
		func(c *CampaignSnapshot) { c.QuotedAt = c.StartsAt.Add(-time.Nanosecond) },
		func(c *CampaignSnapshot) { c.QuotedAt = c.EndsAt },
		func(c *CampaignSnapshot) { c.EndsAt = c.StartsAt },
	} {
		invalid := campaign
		mutate(&invalid)
		if _, err := NewCampaignPurchase("sub-a", "business-a", 7, "basic-3m", true, policy, true, invalid); !errors.Is(err, ErrQualification) {
			t.Fatalf("incomplete or outside-window disclosure accepted: %+v, %v", invalid, err)
		}
	}
}
