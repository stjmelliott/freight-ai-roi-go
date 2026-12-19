package freightairoi

import (
	"errors"
	"fmt"
	"math"
)

// Segment identifies a North American freight transportation operating model.
type Segment string

const (
	SegmentMotorCarrier      Segment = "motor_carrier"
	SegmentFreightBroker     Segment = "freight_broker"
	SegmentPrivateFleet      Segment = "private_fleet"
	Segment3PL               Segment = "3pl"
	SegmentIntermodalDrayage Segment = "intermodal_drayage"
	SegmentReeferColdChain   Segment = "reefer_cold_chain"
	SegmentBulkAggregate     Segment = "bulk_aggregate"
)

// WorkloadProfile defines baseline operational metrics and target automation
// assumptions for a freight transportation company evaluating AI adoption.
type WorkloadProfile struct {
	Segment                   Segment
	MonthlyLoads              int
	Dispatchers               int
	AvgDispatcherHourlyCost   float64
	CheckCallsPerLoad         float64
	MinutesPerCheckCall       float64
	CheckCallAutomationRate   float64
	DetentionEligibleRate     float64
	AvgDetentionClaimUSD      float64
	DetentionRecoveryLift     float64
	AnnualCarrierOnboardings  int
	DoubleBrokerIncidentRate  float64
	AvgFraudClaimCostUSD      float64
	FraudMitigationRate       float64
	MonthlyEDIExceptions      int
	CostPerEDIExceptionUSD    float64
	EDIExceptionReductionRate float64
	ImplementationCostUSD     float64
	AnnualSoftwareCostUSD     float64
}

// ROIBreakdown captures annualized operational savings, payback period, and
// multi-year net value produced by [CalculateROI].
type ROIBreakdown struct {
	Segment                        Segment
	AnnualLoads                    int
	AnnualDispatchHoursSaved       float64
	AnnualDispatchLaborSavingsUSD  float64
	AnnualDetentionRecoveryLiftUSD float64
	AnnualFraudAvoidanceUSD        float64
	AnnualEDIExceptionSavingsUSD   float64
	TotalAnnualGrossBenefitUSD     float64
	NetFirstYearValueUSD           float64
	NetAnnualSteadyStateUSD        float64
	// PaybackMonths is the number of months required to recover one-time
	// ImplementationCostUSD from net steady-state monthly savings.
	// Returns 0 when ImplementationCostUSD is 0 and steady-state value is positive,
	// or -1 when NetAnnualSteadyStateUSD is zero or negative.
	PaybackMonths        float64
	FirstYearROIPercent  float64
	ThreeYearNetValueUSD float64
}

// DefaultProfile returns conservative operational benchmarks calibrated for
// the requested freight transportation segment. Organizations should replace
// these values with actual dispatch, billing, and claims data during a
// Strong Tower Consulting discovery engagement (https://strongtoweronline.com/ai-consulting).
func DefaultProfile(segment Segment) WorkloadProfile {
	switch segment {
	case SegmentFreightBroker:
		return WorkloadProfile{
			Segment:                   SegmentFreightBroker,
			MonthlyLoads:              1400,
			Dispatchers:               12,
			AvgDispatcherHourlyCost:   38.00,
			CheckCallsPerLoad:         3.2,
			MinutesPerCheckCall:       5.5,
			CheckCallAutomationRate:   0.65,
			DetentionEligibleRate:     0.08,
			AvgDetentionClaimUSD:      165.00,
			DetentionRecoveryLift:     0.22,
			AnnualCarrierOnboardings:  650,
			DoubleBrokerIncidentRate:  0.008,
			AvgFraudClaimCostUSD:      14500.00,
			FraudMitigationRate:       0.75,
			MonthlyEDIExceptions:      210,
			CostPerEDIExceptionUSD:    24.00,
			EDIExceptionReductionRate: 0.60,
			ImplementationCostUSD:     38000.00,
			AnnualSoftwareCostUSD:     28000.00,
		}
	case SegmentPrivateFleet:
		return WorkloadProfile{
			Segment:                   SegmentPrivateFleet,
			MonthlyLoads:              950,
			Dispatchers:               6,
			AvgDispatcherHourlyCost:   42.00,
			CheckCallsPerLoad:         1.8,
			MinutesPerCheckCall:       4.5,
			CheckCallAutomationRate:   0.60,
			DetentionEligibleRate:     0.05,
			AvgDetentionClaimUSD:      140.00,
			DetentionRecoveryLift:     0.25,
			AnnualCarrierOnboardings:  45,
			DoubleBrokerIncidentRate:  0.002,
			AvgFraudClaimCostUSD:      12000.00,
			FraudMitigationRate:       0.70,
			MonthlyEDIExceptions:      135,
			CostPerEDIExceptionUSD:    26.00,
			EDIExceptionReductionRate: 0.65,
			ImplementationCostUSD:     32000.00,
			AnnualSoftwareCostUSD:     22000.00,
		}
	case Segment3PL:
		return WorkloadProfile{
			Segment:                   Segment3PL,
			MonthlyLoads:              2200,
			Dispatchers:               18,
			AvgDispatcherHourlyCost:   40.00,
			CheckCallsPerLoad:         2.9,
			MinutesPerCheckCall:       5.0,
			CheckCallAutomationRate:   0.65,
			DetentionEligibleRate:     0.10,
			AvgDetentionClaimUSD:      185.00,
			DetentionRecoveryLift:     0.25,
			AnnualCarrierOnboardings:  500,
			DoubleBrokerIncidentRate:  0.006,
			AvgFraudClaimCostUSD:      15000.00,
			FraudMitigationRate:       0.75,
			MonthlyEDIExceptions:      340,
			CostPerEDIExceptionUSD:    25.00,
			EDIExceptionReductionRate: 0.65,
			ImplementationCostUSD:     48000.00,
			AnnualSoftwareCostUSD:     36000.00,
		}
	case SegmentIntermodalDrayage:
		return WorkloadProfile{
			Segment:                   SegmentIntermodalDrayage,
			MonthlyLoads:              1100,
			Dispatchers:               10,
			AvgDispatcherHourlyCost:   41.00,
			CheckCallsPerLoad:         3.5,
			MinutesPerCheckCall:       6.0,
			CheckCallAutomationRate:   0.60,
			DetentionEligibleRate:     0.18,
			AvgDetentionClaimUSD:      225.00,
			DetentionRecoveryLift:     0.30,
			AnnualCarrierOnboardings:  120,
			DoubleBrokerIncidentRate:  0.004,
			AvgFraudClaimCostUSD:      11000.00,
			FraudMitigationRate:       0.70,
			MonthlyEDIExceptions:      290,
			CostPerEDIExceptionUSD:    32.00,
			EDIExceptionReductionRate: 0.65,
			ImplementationCostUSD:     42000.00,
			AnnualSoftwareCostUSD:     30000.00,
		}
	case SegmentReeferColdChain:
		return WorkloadProfile{
			Segment:                   SegmentReeferColdChain,
			MonthlyLoads:              850,
			Dispatchers:               8,
			AvgDispatcherHourlyCost:   42.00,
			CheckCallsPerLoad:         3.4,
			MinutesPerCheckCall:       5.5,
			CheckCallAutomationRate:   0.62,
			DetentionEligibleRate:     0.16,
			AvgDetentionClaimUSD:      240.00,
			DetentionRecoveryLift:     0.28,
			AnnualCarrierOnboardings:  160,
			DoubleBrokerIncidentRate:  0.005,
			AvgFraudClaimCostUSD:      22000.00,
			FraudMitigationRate:       0.75,
			MonthlyEDIExceptions:      175,
			CostPerEDIExceptionUSD:    28.00,
			EDIExceptionReductionRate: 0.62,
			ImplementationCostUSD:     40000.00,
			AnnualSoftwareCostUSD:     28000.00,
		}
	case SegmentBulkAggregate:
		return WorkloadProfile{
			Segment:                   SegmentBulkAggregate,
			MonthlyLoads:              1600,
			Dispatchers:               7,
			AvgDispatcherHourlyCost:   36.00,
			CheckCallsPerLoad:         1.6,
			MinutesPerCheckCall:       4.0,
			CheckCallAutomationRate:   0.58,
			DetentionEligibleRate:     0.09,
			AvgDetentionClaimUSD:      135.00,
			DetentionRecoveryLift:     0.25,
			AnnualCarrierOnboardings:  90,
			DoubleBrokerIncidentRate:  0.002,
			AvgFraudClaimCostUSD:      9000.00,
			FraudMitigationRate:       0.65,
			MonthlyEDIExceptions:      240,
			CostPerEDIExceptionUSD:    22.00,
			EDIExceptionReductionRate: 0.68,
			ImplementationCostUSD:     34000.00,
			AnnualSoftwareCostUSD:     24000.00,
		}
	default:
		return WorkloadProfile{
			Segment:                   SegmentMotorCarrier,
			MonthlyLoads:              1200,
			Dispatchers:               9,
			AvgDispatcherHourlyCost:   39.00,
			CheckCallsPerLoad:         2.5,
			MinutesPerCheckCall:       5.0,
			CheckCallAutomationRate:   0.65,
			DetentionEligibleRate:     0.12,
			AvgDetentionClaimUSD:      185.00,
			DetentionRecoveryLift:     0.26,
			AnnualCarrierOnboardings:  140,
			DoubleBrokerIncidentRate:  0.004,
			AvgFraudClaimCostUSD:      13500.00,
			FraudMitigationRate:       0.72,
			MonthlyEDIExceptions:      180,
			CostPerEDIExceptionUSD:    25.00,
			EDIExceptionReductionRate: 0.65,
			ImplementationCostUSD:     36000.00,
			AnnualSoftwareCostUSD:     26000.00,
		}
	}
}

// Validate checks that all quantities and rate ratios in WorkloadProfile are
// mathematically valid and within realistic bounds.
func (p WorkloadProfile) Validate() error {
	if p.MonthlyLoads <= 0 {
		return errors.New("monthly loads must be greater than zero")
	}
	if p.Dispatchers < 1 {
		return errors.New("dispatchers must be at least 1")
	}
	if p.AvgDispatcherHourlyCost < 0 {
		return errors.New("average dispatcher hourly cost cannot be negative")
	}
	if p.CheckCallsPerLoad < 0 || p.MinutesPerCheckCall < 0 {
		return errors.New("check-call frequency and duration cannot be negative")
	}
	if p.AvgDetentionClaimUSD < 0 || p.AvgFraudClaimCostUSD < 0 || p.CostPerEDIExceptionUSD < 0 {
		return errors.New("unit cost inputs cannot be negative")
	}
	if p.AnnualCarrierOnboardings < 0 || p.MonthlyEDIExceptions < 0 {
		return errors.New("onboarding and EDI exception counts cannot be negative")
	}
	if p.ImplementationCostUSD < 0 || p.AnnualSoftwareCostUSD < 0 {
		return errors.New("implementation and software costs cannot be negative")
	}
	rates := []struct {
		name string
		val  float64
	}{
		{"check_call_automation_rate", p.CheckCallAutomationRate},
		{"detention_eligible_rate", p.DetentionEligibleRate},
		{"detention_recovery_lift", p.DetentionRecoveryLift},
		{"double_broker_incident_rate", p.DoubleBrokerIncidentRate},
		{"fraud_mitigation_rate", p.FraudMitigationRate},
		{"edi_exception_reduction_rate", p.EDIExceptionReductionRate},
	}
	for _, r := range rates {
		if math.IsNaN(r.val) || r.val < 0 || r.val > 1 {
			return fmt.Errorf("%s must be between 0.0 and 1.0 inclusive", r.name)
		}
	}
	return nil
}

// CalculateROI computes deterministic annualized savings, payback period, and
// 3-year net financial value for a freight AI consulting and automation program.
func CalculateROI(p WorkloadProfile) (ROIBreakdown, error) {
	if err := p.Validate(); err != nil {
		return ROIBreakdown{}, err
	}

	segment := p.Segment
	if segment == "" {
		segment = SegmentMotorCarrier
	}

	annualLoads := p.MonthlyLoads * 12

	// 1. Dispatch check-call labor hours saved.
	annualCheckCallMinutes := float64(annualLoads) * p.CheckCallsPerLoad * p.MinutesPerCheckCall
	dispatchHoursSaved := (annualCheckCallMinutes * p.CheckCallAutomationRate) / 60.0
	dispatchLaborSavings := dispatchHoursSaved * p.AvgDispatcherHourlyCost

	// 2. Detention recovery lift from verified geofence proof packets.
	detentionEvents := float64(annualLoads) * p.DetentionEligibleRate
	detentionLiftUSD := detentionEvents * p.AvgDetentionClaimUSD * p.DetentionRecoveryLift

	// 3. Carrier onboarding fraud & double-brokering loss avoidance.
	expectedIncidents := float64(p.AnnualCarrierOnboardings) * p.DoubleBrokerIncidentRate
	fraudAvoidanceUSD := expectedIncidents * p.AvgFraudClaimCostUSD * p.FraudMitigationRate

	// 4. EDI & pre-billing exception cost reduction.
	annualEDIExceptions := float64(p.MonthlyEDIExceptions * 12)
	ediSavingsUSD := annualEDIExceptions * p.CostPerEDIExceptionUSD * p.EDIExceptionReductionRate

	totalGross := dispatchLaborSavings + detentionLiftUSD + fraudAvoidanceUSD + ediSavingsUSD
	netSteadyState := totalGross - p.AnnualSoftwareCostUSD
	netFirstYear := netSteadyState - p.ImplementationCostUSD
	threeYearNet := (netSteadyState * 3.0) - p.ImplementationCostUSD

	var paybackMonths float64
	if netSteadyState <= 0 {
		paybackMonths = -1
	} else if p.ImplementationCostUSD == 0 {
		paybackMonths = 0
	} else {
		paybackMonths = (p.ImplementationCostUSD / netSteadyState) * 12.0
	}

	totalYearOneInvestment := p.ImplementationCostUSD + p.AnnualSoftwareCostUSD
	var firstYearROIPct float64
	if totalYearOneInvestment > 0 {
		firstYearROIPct = (netFirstYear / totalYearOneInvestment) * 100.0
	}

	return ROIBreakdown{
		Segment:                        segment,
		AnnualLoads:                    annualLoads,
		AnnualDispatchHoursSaved:       round2(dispatchHoursSaved),
		AnnualDispatchLaborSavingsUSD:  round2(dispatchLaborSavings),
		AnnualDetentionRecoveryLiftUSD: round2(detentionLiftUSD),
		AnnualFraudAvoidanceUSD:        round2(fraudAvoidanceUSD),
		AnnualEDIExceptionSavingsUSD:   round2(ediSavingsUSD),
		TotalAnnualGrossBenefitUSD:     round2(totalGross),
		NetFirstYearValueUSD:           round2(netFirstYear),
		NetAnnualSteadyStateUSD:        round2(netSteadyState),
		PaybackMonths:                  round2(paybackMonths),
		FirstYearROIPercent:            round2(firstYearROIPct),
		ThreeYearNetValueUSD:           round2(threeYearNet),
	}, nil
}

func round2(v float64) float64 {
	return math.Round(v*100) / 100
}
