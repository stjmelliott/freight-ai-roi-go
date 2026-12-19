package freightairoi

import (
	"math"
	"testing"
)

func TestCalculateROIMotorCarrierDefault(t *testing.T) {
	p := DefaultProfile(SegmentMotorCarrier)
	res, err := CalculateROI(p)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.AnnualLoads != 14400 {
		t.Fatalf("expected 14400 annual loads, got %d", res.AnnualLoads)
	}
	// Dispatch hours saved: 14400 * 2.5 * 5.0 * 0.65 / 60 = 1950.00
	if res.AnnualDispatchHoursSaved != 1950.00 {
		t.Fatalf("expected 1950.00 dispatch hours saved, got %.2f", res.AnnualDispatchHoursSaved)
	}
	// Dispatch labor savings: 1950 * 39 = 76050.00
	if res.AnnualDispatchLaborSavingsUSD != 76050.00 {
		t.Fatalf("expected 76050.00 labor savings, got %.2f", res.AnnualDispatchLaborSavingsUSD)
	}
	if res.TotalAnnualGrossBenefitUSD <= 100000 {
		t.Fatalf("expected gross benefit > 100000, got %.2f", res.TotalAnnualGrossBenefitUSD)
	}
	if res.PaybackMonths <= 0 || res.PaybackMonths > 12 {
		t.Fatalf("expected practical payback within 12 months, got %.2f", res.PaybackMonths)
	}
	if res.ThreeYearNetValueUSD <= res.NetFirstYearValueUSD {
		t.Fatalf("expected 3-year net value to exceed year-1 net value")
	}
}

func TestAllSegmentDefaultsValid(t *testing.T) {
	segments := []Segment{
		SegmentMotorCarrier,
		SegmentFreightBroker,
		SegmentPrivateFleet,
		Segment3PL,
		SegmentIntermodalDrayage,
		SegmentReeferColdChain,
		SegmentBulkAggregate,
	}
	for _, seg := range segments {
		p := DefaultProfile(seg)
		res, err := CalculateROI(p)
		if err != nil {
			t.Fatalf("segment %s failed ROI calculation: %v", seg, err)
		}
		if res.Segment != seg {
			t.Fatalf("expected segment %s, got %s", seg, res.Segment)
		}
		if res.NetAnnualSteadyStateUSD <= 0 {
			t.Fatalf("expected positive steady-state ROI for %s, got %.2f", seg, res.NetAnnualSteadyStateUSD)
		}
	}
}

func TestCalculateROIValidationErrors(t *testing.T) {
	p := DefaultProfile(SegmentFreightBroker)
	p.MonthlyLoads = 0
	if _, err := CalculateROI(p); err == nil {
		t.Fatal("expected error for zero monthly loads")
	}

	p = DefaultProfile(SegmentFreightBroker)
	p.CheckCallAutomationRate = 1.25
	if _, err := CalculateROI(p); err == nil {
		t.Fatal("expected error for automation rate > 1.0")
	}

	p = DefaultProfile(SegmentFreightBroker)
	p.FraudMitigationRate = math.NaN()
	if _, err := CalculateROI(p); err == nil {
		t.Fatal("expected error for NaN rate")
	}
}

func TestEvaluateReadinessTiers(t *testing.T) {
	cases := []struct {
		name            string
		in              ReadinessInput
		wantTier        ReadinessTier
		wantWeakest     string
		wantTotal       int
	}{
		{
			name: "foundation first",
			in: ReadinessInput{
				Segment:                 SegmentMotorCarrier,
				DataAndTMSHygiene:       6,
				EDIAndDocumentFlow:      8,
				GovernanceAndHumanGates: 5,
				WorkflowStandardization: 9,
				ChangeManagementAndROI:  7,
			},
			wantTier:    TierFoundationFirst,
			wantWeakest: "governance_and_human_gates",
			wantTotal:   35,
		},
		{
			name: "pilot ready",
			in: ReadinessInput{
				Segment:                 SegmentFreightBroker,
				DataAndTMSHygiene:       12,
				EDIAndDocumentFlow:      10,
				GovernanceAndHumanGates: 11,
				WorkflowStandardization: 12,
				ChangeManagementAndROI:  13,
			},
			wantTier:    TierPilotReady,
			wantWeakest: "edi_and_document_flow",
			wantTotal:   58,
		},
		{
			name: "operational scale",
			in: ReadinessInput{
				Segment:                 Segment3PL,
				DataAndTMSHygiene:       16,
				EDIAndDocumentFlow:      15,
				GovernanceAndHumanGates: 17,
				WorkflowStandardization: 14,
				ChangeManagementAndROI:  16,
			},
			wantTier:    TierOperationalScale,
			wantWeakest: "workflow_standardization",
			wantTotal:   78,
		},
		{
			name: "frontier enterprise",
			in: ReadinessInput{
				Segment:                 SegmentReeferColdChain,
				DataAndTMSHygiene:       18,
				EDIAndDocumentFlow:      18,
				GovernanceAndHumanGates: 19,
				WorkflowStandardization: 17,
				ChangeManagementAndROI:  18,
			},
			wantTier:    TierFrontierEnterprise,
			wantWeakest: "workflow_standardization",
			wantTotal:   90,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rep, err := EvaluateReadiness(tc.in)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if rep.TotalScore != tc.wantTotal {
				t.Fatalf("expected total %d, got %d", tc.wantTotal, rep.TotalScore)
			}
			if rep.Tier != tc.wantTier {
				t.Fatalf("expected tier %s, got %s", tc.wantTier, rep.Tier)
			}
			if rep.WeakestPillar != tc.wantWeakest {
				t.Fatalf("expected weakest pillar %s, got %s", tc.wantWeakest, rep.WeakestPillar)
			}
			if len(rep.ActionItems) == 0 {
				t.Fatal("expected non-empty action items")
			}
		})
	}
}

func TestEvaluateReadinessBounds(t *testing.T) {
	_, err := EvaluateReadiness(ReadinessInput{DataAndTMSHygiene: 21})
	if err == nil {
		t.Fatal("expected error for score > 20")
	}
	_, err = EvaluateReadiness(ReadinessInput{ChangeManagementAndROI: -1})
	if err == nil {
		t.Fatal("expected error for negative score")
	}
}
