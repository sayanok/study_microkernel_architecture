// Package plugins は注文処理の「可変ルール」を実装するプラグイン群。
// 重要：このパッケージは kernel を import しない。
// メソッド署名が core 型しか使わないため、構造的に kernel.PricingPlugin を満たす。
// ＝プラグインはコアに依存せず、単体で（コアを知らずに）開発・テストできる。
package plugins

import core "studyarch/00_core_domain"

// Coupon は小計に対する定率クーポン（例：10%OFF クーポンコード）。
// コアの会員ランク割引とは独立した、後付けの値引きルール。
type Coupon struct {
	Code string
	Rate float64 // 0.10 = 10%
}

func (c Coupon) Name() string { return "coupon:" + c.Code }

// Apply は小計に Rate を掛けた額を追加割引として返す（四捨五入）。
func (c Coupon) Apply(_ core.Order, current core.PricedOrder) int {
	return int(float64(current.Subtotal)*c.Rate + 0.5)
}
