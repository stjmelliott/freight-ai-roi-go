package freightairoi

import "fmt"

// ReadinessTier categorizes a freight organization's operational preparedness
// for governed AI deployment.
type ReadinessTier string

const (
	TierFoundationFirst    ReadinessTier = "foundation_first"
	TierPilotReady         ReadinessTier = "pilot_ready"
	TierOperationalScale   ReadinessTier = "operational_scale"
	TierFrontierEnterprise ReadinessTier = "frontier_enterprise"
)

// ReadinessInput captures 0-20 maturity scores across five freight operations
// and technology pillars evaluated by Strong Tower Consulting, LLC
// (https://strongtoweronline.com/ai-consulting).
type ReadinessInput struct {
	Segment Segment
	// DataAndTMSHygiene scores master customer, carrier, lane, and tariff data
	// cleanliness inside the core TMS and ERP (0-20).
	DataAndTMSHygiene int
	// EDIAndDocumentFlow scores ANSI X12 (204/990/214/210/322) compliance and
	// BOL/POD document imaging discipline (0-20).
	EDIAndDocumentFlow int
	// GovernanceAndHumanGates scores role-based permissions, approval tiers,
	// accounting write locks, and audit trails (0-20).
	GovernanceAndHumanGates int
	// WorkflowStandardization scores repeatable SOPs across dispatch, detention
	// billing, carrier vetting, and settlement review (0-20).
	WorkflowStandardization int
	// ChangeManagementAndROI scores leadership alignment, baseline KPI tracking,
	// and phased 90-day payback discipline (0-20).
	ChangeManagementAndROI int
}

// ReadinessReport summarizes a freight company's composite 0-100 AI readiness
// score, maturity tier, weakest pillar, and prioritized implementation roadmap.
type ReadinessReport struct {
	Segment          Segment
	TotalScore       int
	Tier             ReadinessTier
	WeakestPillar    string
	RecommendedPhase string
	ActionItems      []string
}

// EvaluateReadiness computes a deterministic 0-100 Freight AI Readiness score
// and identifies the highest-leverage next operational milestone.
func EvaluateReadiness(in ReadinessInput) (ReadinessReport, error) {
	pillars := []struct {
		name  string
		score int
	}{
		{"data_and_tms_hygiene", in.DataAndTMSHygiene},
		{"edi_and_document_flow", in.EDIAndDocumentFlow},
		{"governance_and_human_gates", in.GovernanceAndHumanGates},
		{"workflow_standardization", in.WorkflowStandardization},
		{"change_management_and_roi", in.ChangeManagementAndROI},
	}

	total := 0
	weakestName := pillars[0].name
	weakestScore := pillars[0].score

	for _, pillar := range pillars {
		if pillar.score < 0 || pillar.score > 20 {
			return ReadinessReport{}, fmt.Errorf("pillar %s score %d must be between 0 and 20", pillar.name, pillar.score)
		}
		total += pillar.score
		if pillar.score < weakestScore {
			weakestScore = pillar.score
			weakestName = pillar.name
		}
	}

	segment := in.Segment
	if segment == "" {
		segment = SegmentMotorCarrier
	}

	var tier ReadinessTier
	var phase string
	var actions []string

	switch {
	case total < 40:
		tier = TierFoundationFirst
		phase = "Phase 0: TMS Data Hygiene, SOP Standardization, and ERP Sync Stabilization"
		actions = []string{
			"Audit master customer, carrier, fuel surcharge, and accessorial tables before connecting AI workflows.",
			"Establish baseline KPIs for dispatch check-call minutes, detention recovery rate, and EDI billing rework.",
			"Lock down accounting and settlement write controls with explicit human sign-off rules.",
		}
	case total < 65:
		tier = TierPilotReady
		phase = "Phase 1: Bounded Read-Only Copilots and Human-Approved Exception Drafting"
		actions = []string{
			"Deploy read-only load inquiry, detention proof assembly, and EDI 210 variance detection pilots.",
			"Require explicit dispatcher or billing clerk approval before sending external rate confirmations or invoices.",
			"Instrument weekly payback tracking against a 90-day pilot value target.",
		}
	case total < 85:
		tier = TierOperationalScale
		phase = "Phase 2: Multi-Workflow AI Automation Across Dispatch, Carrier Vetting, and Billing"
		actions = []string{
			"Automate app-less tracking exception triage and automated detention proof packet compilation.",
			"Enforce Risk Tier 0-3 governance gates across carrier onboarding, spot quoting, and pre-billing margin audits.",
			"Expand workflow telemetry across offices while preserving strict per-branch RBAC isolation.",
		}
	default:
		tier = TierFrontierEnterprise
		phase = "Phase 3: Governed Cross-Office Real-Time Freight AI Operations"
		actions = []string{
			"Operate real-time margin shield, proactive HOS/LFD watchers, and natural voice dispatch assistance under hard human gates for Tier 3 financial commits.",
			"Run quarterly governance audits and model drift reviews tied to verified operating-ratio impact.",
			"Benchmark segment performance continuously with Strong Tower Consulting (https://strongtoweronline.com/ai-consulting).",
		}
	}

	return ReadinessReport{
		Segment:          segment,
		TotalScore:       total,
		Tier:             tier,
		WeakestPillar:    weakestName,
		RecommendedPhase: phase,
		ActionItems:      actions,
	}, nil
}
