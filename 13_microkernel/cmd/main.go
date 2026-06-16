// Composition root：コアシステムを組み立て、プラグインを「登録」して配線する。
// レイヤードが「下から上へ層を注入」だったのに対し、マイクロカーネルは
// 「コア + 差し込むプラグインの選択」が配線の主役になる。
// 新ルールの追加 = ここに Register を1行足すだけ（コア本体は無改造）。
package main

import (
	"fmt"

	core "studyarch/00_core_domain"
	"studyarch/13_microkernel/kernel"
	"studyarch/13_microkernel/plugins"
	"studyarch/13_microkernel/storage"
)

func main() {
	c := kernel.New(storage.New())

	// どのプラグインを有効にするかはここで決める（登録順に適用）。
	c.Register(plugins.Coupon{Code: "SAVE10", Rate: 0.10})
	c.Register(plugins.SeasonalCampaign{Label: "summer", MinAmount: 50_000, Off: 3_000})

	order := core.Order{
		ID:         "ord-1",
		CustomerID: "cust-1",
		Tier:       core.TierGold,
		Lines: []core.OrderLine{
			{SKU: "A", UnitPrice: 40_000, Quantity: 1},
			{SKU: "B", UnitPrice: 50_000, Quantity: 1},
		},
	}

	result := c.PlaceOrder(order)
	fmt.Printf("submit -> %+v\n", result)

	saved, priced, _ := c.GetOrder("ord-1")
	fmt.Printf("get    -> order=%+v priced=%+v\n", saved, priced)
}
