package core

import "testing"

func baseOrder() Order {
	return Order{
		ID: "o1", CustomerID: "c1", Tier: TierRegular,
		Lines: []OrderLine{{SKU: "A", UnitPrice: 10_000, Quantity: 2}},
	}
}

func TestCalculateSubtotal(t *testing.T) {
	if got := CalculateSubtotal(baseOrder()); got != 20_000 {
		t.Errorf("小計 = %d, want 20000", got)
	}
}

func TestCalculateDiscount(t *testing.T) {
	cases := []struct {
		name  string
		order Order
		want  int
	}{
		{"regular は割引なし", baseOrder(), 0},
		{"gold は 5%", func() Order { o := baseOrder(); o.Tier = TierGold; return o }(), 1_000},
		{"高額注文(>=10万)は +5% ボーナス", Order{
			Tier: TierGold, Lines: []OrderLine{{SKU: "A", UnitPrice: 100_000, Quantity: 1}},
		}, 10_000},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := CalculateDiscount(c.order); got != c.want {
				t.Errorf("割引 = %d, want %d", got, c.want)
			}
		})
	}
}

func TestPriceOrder(t *testing.T) {
	o := baseOrder()
	o.Tier = TierGold
	got := PriceOrder(o)
	want := PricedOrder{Subtotal: 20_000, Discount: 1_000, Total: 19_000}
	if got != want {
		t.Errorf("PriceOrder = %+v, want %+v", got, want)
	}
}
