// Package storage はコアシステムが使う保管の具象実装。
// kernel を import せず、core 型に合わせたメソッドで構造的に kernel.Repository を満たす。
// 保管はマイクロカーネルでは「システムを動かす最小機能」側（コア寄り）に置く。
package storage

import core "studyarch/00_core_domain"

type record struct {
	order  core.Order
	priced core.PricedOrder
}

type InMemory struct {
	rows map[string]record
}

func New() *InMemory {
	return &InMemory{rows: map[string]record{}}
}

func (m *InMemory) Save(order core.Order, priced core.PricedOrder) {
	m.rows[order.ID] = record{order: order, priced: priced}
}

func (m *InMemory) FindByID(id string) (core.Order, core.PricedOrder, bool) {
	r, ok := m.rows[id]
	if !ok {
		return core.Order{}, core.PricedOrder{}, false
	}
	return r.order, r.priced, true
}
