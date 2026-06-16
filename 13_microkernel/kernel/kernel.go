// Package kernel はマイクロカーネルの「コアシステム」。
// システムを動かす最小機能だけを持つ：注文を受け、コアの基本価格を計算し、
// 登録済みプラグインに価格を加工させ、保存する。
// コアは個々のルール（クーポン・季節セール等）の中身を一切知らない。
package kernel

import core "studyarch/00_core_domain"

// PricingPlugin はプラグイン契約（コアとプラグインの唯一の境界）。
// 署名は core 型と組み込み型しか使わないので、プラグイン側は kernel を
// import せずに構造的にこの契約を満たせる ＝ プラグインはコアに依存しない。
//
// Apply は注文と「現時点の価格」を受け取り、追加で差し引く割引額（円, 0以上）を返す。
// 値引きを行わないプラグインは 0 を返す（＝そのプラグインは適用されなかった）。
type PricingPlugin interface {
	Name() string
	Apply(order core.Order, current core.PricedOrder) int
}

// Repository はコアシステムが使う保管の抽象。具象は composition root で注入する。
// （比較軸「DB依存の注入法」の対象：レイヤードと同じく core 型に合わせた構造的充足）
type Repository interface {
	Save(order core.Order, priced core.PricedOrder)
	FindByID(id string) (core.Order, core.PricedOrder, bool)
}

// Core はマイクロカーネル本体。プラグインのレジストリと保管だけを持つ。
type Core struct {
	repo    Repository
	plugins []PricingPlugin
}

func New(repo Repository) *Core {
	return &Core{repo: repo}
}

// Register はプラグインをレジストリに登録する。登録順に適用される。
func (c *Core) Register(p PricingPlugin) {
	c.plugins = append(c.plugins, p)
}

type PlaceOrderResult struct {
	ID             string
	Subtotal       int
	Discount       int
	Total          int
	AppliedPlugins []string // 実際に値引きを行ったプラグイン名（適用順）
}

// PlaceOrder は注文を確定する。
// 1) コアの基本価格計算（core.PriceOrder）
// 2) 登録済みプラグインを順に呼び、追加割引を積み上げる
// 3) 保存して結果を返す
// 業務ルールの可変部分はすべてプラグイン側にあり、この骨格は無改造のまま増減できる。
func (c *Core) PlaceOrder(order core.Order) PlaceOrderResult {
	priced := core.PriceOrder(order)

	var applied []string
	for _, p := range c.plugins {
		extra := p.Apply(order, priced)
		if extra <= 0 {
			continue
		}
		priced.Discount += extra
		priced.Total = priced.Subtotal - priced.Discount
		applied = append(applied, p.Name())
	}

	c.repo.Save(order, priced)
	return PlaceOrderResult{
		ID:             order.ID,
		Subtotal:       priced.Subtotal,
		Discount:       priced.Discount,
		Total:          priced.Total,
		AppliedPlugins: applied,
	}
}

// GetOrder は確定済み注文を取得する。保管に委譲するだけ。
func (c *Core) GetOrder(id string) (core.Order, core.PricedOrder, bool) {
	return c.repo.FindByID(id)
}
