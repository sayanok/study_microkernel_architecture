package kernel

import (
	"testing"

	core "studyarch/00_core_domain"
)

// fakeRepository はコアが Repository 抽象だけに依存している証拠（DB なしで動く）。
type fakeRepository struct {
	saved []core.PricedOrder
}

func (f *fakeRepository) Save(_ core.Order, priced core.PricedOrder) {
	f.saved = append(f.saved, priced)
}

func (f *fakeRepository) FindByID(string) (core.Order, core.PricedOrder, bool) {
	return core.Order{}, core.PricedOrder{}, false
}

// fixedPlugin はテスト用の最小プラグイン。固定額を値引きする。
// kernel を import せずに PricingPlugin を満たせることもここで確認できる。
type fixedPlugin struct {
	name   string
	amount int
}

func (p fixedPlugin) Name() string                          { return p.name }
func (p fixedPlugin) Apply(core.Order, core.PricedOrder) int { return p.amount }

func goldOrder() core.Order {
	return core.Order{
		ID: "o1", CustomerID: "c1", Tier: core.TierGold,
		Lines: []core.OrderLine{{SKU: "A", UnitPrice: 20_000, Quantity: 1}},
	}
}

func TestPlaceOrder_NoPlugins(t *testing.T) {
	repo := &fakeRepository{}
	c := New(repo)

	got := c.PlaceOrder(goldOrder())
	// プラグインなし＝コアの基本価格のまま（gold 5% = 1,000）
	if got.Discount != 1_000 || got.Total != 19_000 {
		t.Errorf("基本価格が崩れている: %+v", got)
	}
	if len(got.AppliedPlugins) != 0 {
		t.Errorf("適用プラグインは無いはず: %+v", got.AppliedPlugins)
	}
}

func TestPlaceOrder_PluginsStack(t *testing.T) {
	repo := &fakeRepository{}
	c := New(repo)
	c.Register(fixedPlugin{name: "coupon", amount: 500})
	c.Register(fixedPlugin{name: "noop", amount: 0}) // 0 を返すと適用扱いにしない
	c.Register(fixedPlugin{name: "campaign", amount: 1_000})

	got := c.PlaceOrder(goldOrder())
	// 基本 1,000 + 500 + 1,000 = 2,500 値引き
	want := PlaceOrderResult{
		ID: "o1", Subtotal: 20_000, Discount: 2_500, Total: 17_500,
		AppliedPlugins: []string{"coupon", "campaign"},
	}
	if got.Subtotal != want.Subtotal || got.Discount != want.Discount || got.Total != want.Total {
		t.Errorf("価格 = %+v, want %+v", got, want)
	}
	if len(got.AppliedPlugins) != 2 || got.AppliedPlugins[0] != "coupon" || got.AppliedPlugins[1] != "campaign" {
		t.Errorf("適用順が違う: %+v", got.AppliedPlugins)
	}
	if len(repo.saved) != 1 || repo.saved[0].Total != 17_500 {
		t.Errorf("保管へ確定額が渡っていない: %+v", repo.saved)
	}
}
