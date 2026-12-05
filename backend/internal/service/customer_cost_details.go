package service

import "math"

// CustomerCostDetails records request-time customer price evidence. It does
// not replace the usage log totals or the settled billing command.
type CustomerCostDetails struct {
	ProbePenalty                 *ProbePenaltyReceipt      `json:"probe_penalty,omitempty"`
	ImageMinimumCharge           float64                   `json:"image_minimum_charge,omitempty"`
	ImageMinimumChargeAdjustment float64                   `json:"image_minimum_charge_adjustment,omitempty"`
	CacheCostDetails             []CustomerCacheCostDetail `json:"cache_cost_details,omitempty"`
	Version                      int                       `json:"version"`
	FreeFast                     bool                      `json:"free_fast"`
	FreeUltrafast                bool                      `json:"free_ultrafast,omitempty"`
	InputCost                    float64                   `json:"input_cost"`
	OutputCost                   float64                   `json:"output_cost"`
	ImageInputCost               float64                   `json:"image_input_cost"`
	ImageOutputCost              float64                   `json:"image_output_cost"`
	CacheCreationCost            float64                   `json:"cache_creation_cost"`
	CacheReadCost                float64                   `json:"cache_read_cost"`
	TotalCost                    float64                   `json:"total_cost"`
	ActualCost                   float64                   `json:"actual_cost"`
	Multiplier                   float64                   `json:"multiplier"`
}

// CustomerCacheCostDetail preserves per-bucket evidence on upstream version 2 rows.
type CustomerCacheCostDetail struct {
	Kind      string  `json:"kind"`
	Tokens    int     `json:"tokens"`
	UnitPrice float64 `json:"unit_price"`
}

// Capture the already-resolved Standard quote. Non-token and additive tool
// charges do not have a complete breakdown in this schema.
func newFreeFastCustomerCostDetails(cost *CostBreakdown, multiplier float64) *CustomerCostDetails {
	if cost == nil || (cost.BillingMode != "" && cost.BillingMode != string(BillingModeToken)) {
		return nil
	}
	for _, value := range []float64{cost.InputCost, cost.OutputCost, cost.ImageInputCost, cost.ImageOutputCost, cost.CacheCreationCost, cost.CacheReadCost, cost.TotalCost, cost.ActualCost, multiplier} {
		if math.IsNaN(value) || math.IsInf(value, 0) || value < 0 {
			return nil
		}
	}
	sum := cost.InputCost + cost.OutputCost + cost.ImageInputCost + cost.ImageOutputCost + cost.CacheCreationCost + cost.CacheReadCost
	if math.Abs(sum-cost.TotalCost) > 1e-12*math.Max(1, cost.TotalCost) ||
		math.Abs(sum*multiplier-cost.ActualCost) > 1e-12*math.Max(1, cost.ActualCost) {
		return nil
	}
	return &CustomerCostDetails{
		Version: 1, FreeFast: true, InputCost: cost.InputCost, OutputCost: cost.OutputCost,
		ImageInputCost: cost.ImageInputCost, ImageOutputCost: cost.ImageOutputCost,
		CacheCreationCost: cost.CacheCreationCost, CacheReadCost: cost.CacheReadCost,
		TotalCost: cost.TotalCost, ActualCost: cost.ActualCost, Multiplier: multiplier,
	}
}
