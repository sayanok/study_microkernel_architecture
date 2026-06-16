package plugins

import (
	"testing"

	core "studyarch/00_core_domain"
)

func TestCouponApply(t *testing.T) {
	c := Coupon{Code: "SAVE10", Rate: 0.10}
	got := c.Apply(core.Order{}, core.PricedOrder{Subtotal: 20_000})
	if got != 2_000 {
		t.Errorf("クーポン値引き = %d, want 2000", got)
	}
	if c.Name() != "coupon:SAVE10" {
		t.Errorf("Name = %q", c.Name())
	}
}

func TestSeasonalApply(t *testing.T) {
	s := SeasonalCampaign{Label: "summer", MinAmount: 50_000, Off: 3_000}

	if got := s.Apply(core.Order{}, core.PricedOrder{Subtotal: 49_999}); got != 0 {
		t.Errorf("閾値未満は適用しない: %d", got)
	}
	if got := s.Apply(core.Order{}, core.PricedOrder{Subtotal: 50_000}); got != 3_000 {
		t.Errorf("閾値以上は定額値引き: %d, want 3000", got)
	}
}
