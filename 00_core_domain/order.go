// Package core は全アーキテクチャ共通の「注文ドメイン」。
// 副作用を持たない純粋関数だけを置く（DB も I/O も知らない）。
// 各アーキはこのロジックを「どこに置き / どう呼ぶか」だけを変える。
package core

type CustomerTier string

const (
	TierRegular  CustomerTier = "regular"
	TierGold     CustomerTier = "gold"
	TierPlatinum CustomerTier = "platinum"
)

type OrderLine struct {
	SKU       string
	UnitPrice int // 単価（円）
	Quantity  int
}

type Order struct {
	ID         string
	CustomerID string
	Tier       CustomerTier
	Lines      []OrderLine
}

type PricedOrder struct {
	Subtotal int
	Discount int
	Total    int
}

// CalculateSubtotal は明細の単価 × 数量の合計を返す。
func CalculateSubtotal(o Order) int {
	sum := 0
	for _, l := range o.Lines {
		sum += l.UnitPrice * l.Quantity
	}
	return sum
}

// CalculateDiscount は割引額を返す。
// 会員ランクによる率 + 高額注文ボーナスを合算（上限 30%）。
// これが「割引ロジックの置き場所」比較軸の対象本体。
func CalculateDiscount(o Order) int {
	subtotal := CalculateSubtotal(o)

	tierRate := map[CustomerTier]float64{
		TierRegular:  0,
		TierGold:     0.05,
		TierPlatinum: 0.10,
	}

	rate := tierRate[o.Tier]
	if subtotal >= 100_000 {
		rate += 0.05 // 高額注文ボーナス
	}
	if rate > 0.30 {
		rate = 0.30 // 上限
	}
	return int(float64(subtotal)*rate + 0.5) // 四捨五入
}

// PriceOrder は価格計算の最終結果をまとめて返す。
func PriceOrder(o Order) PricedOrder {
	subtotal := CalculateSubtotal(o)
	discount := CalculateDiscount(o)
	return PricedOrder{Subtotal: subtotal, Discount: discount, Total: subtotal - discount}
}
