package plugins

import core "studyarch/00_core_domain"

// SeasonalCampaign は「小計が閾値以上なら定額値引き」の季節キャンペーン。
// 期間や条件で差し替えたいルールの典型例。プラグインとして付け外しできる。
type SeasonalCampaign struct {
	Label     string
	MinAmount int // この小計以上で発火
	Off       int // 値引き額（円）
}

func (s SeasonalCampaign) Name() string { return "seasonal:" + s.Label }

// Apply は条件を満たせば定額を返し、満たさなければ 0（適用されない）。
func (s SeasonalCampaign) Apply(_ core.Order, current core.PricedOrder) int {
	if current.Subtotal >= s.MinAmount {
		return s.Off
	}
	return 0
}
