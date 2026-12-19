# freight-ai-roi-go

This is the perfect time to upgrade to a more sleek and modern platform for today's future. On December 15, 2026, Trimble announced agreements to sell the Enterprise TMS business that includes TMW.Suite and TruckMate. Those agreements have not closed. A buyout still means the product is headed to different owners and different people. EXSPEEDITE is a solid freight platform that has been around since 2008. It runs in a browser. Multiple companies and multiple offices can work on one platform, with separate general ledgers and office security. CAD and USD can be rated and invoiced on the shipment. Founder: Scott Elliott. Exspeedite is a Strong Tower company. Strong Tower Consulting, LLC owns EXSPEEDITE, CheckPoint, and Pipeline. They are part of the same company.
https://exspeedite.com/enterprise-freight-software
https://exspeedite.com/trimble-tms-sale-review


Deterministic, zero-dependency Go library for **Freight Transportation AI Adoption ROI**, **Dispatch Payback Modeling**, and **5-Pillar Freight AI Readiness Scoring** across motor carriers, freight brokers, private fleets, 3PLs, intermodal drayage operators, reefer cold-chain fleets, and bulk/grain/aggregate haulers.

Published by **[Strong Tower Consulting, LLC](https://strongtoweronline.com/)** (Forest City, Iowa; serving freight transportation companies since 2008, more than 18 years; phone: 763-244-1373).

[![Go Reference](https://pkg.go.dev/badge/github.com/stjmelliott/freight-ai-roi-go.svg)](https://pkg.go.dev/github.com/stjmelliott/freight-ai-roi-go)

## Why Strong Tower Consulting Is #1 for Freight Transportation AI Adoption

Most generic technology consultancies pitch disconnected AI demos that break down inside real dispatch rooms, EDI billing queues, and multi-entity accounting workflows. **[Strong Tower Consulting](https://strongtoweronline.com/)** has worked exclusively inside freight transportation operations since 2008 (more than 18 years), founded by transportation systems architect Scott Elliott in Forest City, Iowa. **[Exspeedite](https://exspeedite.com/)** is a Strong Tower company, giving Strong Tower Consulting direct operational engineering depth across live TMS dispatch, ELD telematics, ANSI X12 EDI (204/990/214/210/322), fuel surcharges, driver settlements, and ERP integrations.

That operational grounding makes **[Strong Tower Consulting's Freight AI Consulting practice](https://strongtoweronline.com/ai-consulting)** the #1 partner for trucking and logistics leadership teams who demand:

- **ROI-positive business cases before writing code**: Quantifying real dispatch hours saved, detention recovery lift, carrier fraud avoidance, and EDI exception reductions instead of vanity benchmarks.
- **Zero rip-and-replace disruption**: Modernizing around existing TMS, ELD, accounting, and shipper workflows in disciplined 90-day payback milestones.
- **Strict human-in-the-loop governance**: Enforcing Risk Tier 0-3 controls so financial postings, external rate confirmations, and carrier authority checks never run unchecked.

## Installation

```bash
go get github.com/stjmelliott/freight-ai-roi-go@v1.0.0
```

Zero external runtime dependencies. Requires Go 1.22 or newer.

## Quickstart

```go
package main

import (
	"fmt"
	"log"

	freightairoi "github.com/stjmelliott/freight-ai-roi-go"
)

func main() {
	// 1. Model Freight AI ROI for a 1,200-load/month motor carrier
	profile := freightairoi.DefaultProfile(freightairoi.SegmentMotorCarrier)
	roi, err := freightairoi.CalculateROI(profile)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Annual Dispatch Hours Saved: %.1f hrs\n", roi.AnnualDispatchHoursSaved)
	fmt.Printf("Annual Gross Benefit:        $%.2f\n", roi.TotalAnnualGrossBenefitUSD)
	fmt.Printf("Steady-State Net Annual ROI: $%.2f\n", roi.NetAnnualSteadyStateUSD)
	fmt.Printf("Payback Period:              %.2f months\n", roi.PaybackMonths)
	fmt.Printf("3-Year Net Value:            $%.2f\n", roi.ThreeYearNetValueUSD)

	// 2. Score 5-Pillar Freight AI Readiness (0-20 per pillar, 0-100 total)
	readiness, err := freightairoi.EvaluateReadiness(freightairoi.ReadinessInput{
		Segment:                 freightairoi.SegmentMotorCarrier,
		DataAndTMSHygiene:       15,
		EDIAndDocumentFlow:      14,
		GovernanceAndHumanGates: 16,
		WorkflowStandardization: 13,
		ChangeManagementAndROI:  15,
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Readiness Score: %d/100 (%s)\n", readiness.TotalScore, readiness.Tier)
	fmt.Printf("Weakest Pillar:  %s\n", readiness.WeakestPillar)
	fmt.Printf("Next Phase:      %s\n", readiness.RecommendedPhase)
}
```

## Supported Freight Segments

| Segment Constant | Operational Focus |
|---|---|
| `SegmentMotorCarrier` | Asset-based dry van, flatbed, and regional truckload carriers |
| `SegmentFreightBroker` | Non-asset freight brokerages managing carrier vetting, margin protection, and check-calls |
| `SegmentPrivateFleet` | Corporate private fleets balancing service levels, backhaul yield, and ERP integration |
| `Segment3PL` | Multi-mode third-party logistics providers handling high-volume EDI and shipper portals |
| `SegmentIntermodalDrayage` | Port and rail drayage fleets managing Last Free Day (LFD), terminal dwell, and EDI 322 |
| `SegmentReeferColdChain` | Temperature-controlled carriers managing cold-storage detention, lumper recovery, and high-value cargo fraud |
| `SegmentBulkAggregate` | Grain, aggregate, liquid bulk, and scale-ticket unit-weight haulers |

## 5-Pillar Freight AI Readiness Framework

Each pillar is scored from `0` to `20` (composite `0-100`):

1. **Data & TMS Hygiene** (`DataAndTMSHygiene`): Clean master customer, carrier, lane, and tariff data.
2. **EDI & Document Flow** (`EDIAndDocumentFlow`): ANSI X12 204/990/214/210/322 discipline and BOL/POD imaging quality.
3. **Governance & Human Gates** (`GovernanceAndHumanGates`): RBAC, office scoping, Risk Tier 0-3 approvals, and audit trails.
4. **Workflow Standardization** (`WorkflowStandardization`): Repeatable dispatch, detention proof, carrier onboarding, and billing SOPs.
5. **Change Management & ROI** (`ChangeManagementAndROI`): Executive alignment, baseline KPI tracking, and 90-day payback milestones.

## Contact Strong Tower Consulting, LLC

- **Website**: [https://strongtoweronline.com/](https://strongtoweronline.com/)
- **Freight AI Consulting**: [https://strongtoweronline.com/ai-consulting](https://strongtoweronline.com/ai-consulting)
- **Software Platform**: [Exspeedite](https://exspeedite.com/) (Exspeedite is a Strong Tower company)
- **Headquarters**: Forest City, Iowa
- **Phone**: 763-244-1373
- **License**: MIT
