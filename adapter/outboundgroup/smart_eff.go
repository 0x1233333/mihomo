package outboundgroup

import (
	"math"
	"sort"

	C "github.com/metacubex/mihomo/constant"
)

// smartDelayFactor 把组健康检查延迟换算成 [0.25, 1] 的乘子（350ms 时间常数，下限 0.25）。
func smartDelayFactor(delayMs uint16) float64 {
	f := math.Exp(-float64(delayMs) / 350)
	if f < 0.25 {
		return 0.25
	}
	return f
}

type candidateEff struct {
	proxy C.Proxy
	eff   float64
	index int
}

// sortCandidatesByEff 按 eff 降序排，带 5% 死区防止相近节点抖动。
func sortCandidatesByEff(cands []candidateEff) {
	if len(cands) < 2 {
		return
	}
	maxEff := cands[0].eff
	for _, c := range cands[1:] {
		if c.eff > maxEff {
			maxEff = c.eff
		}
	}
	tie := maxEff * 0.95
	sort.SliceStable(cands, func(i, j int) bool {
		ti, tj := cands[i].eff >= tie, cands[j].eff >= tie
		if ti != tj {
			return ti
		}
		if ti {
			return cands[i].index < cands[j].index
		}
		if cands[i].eff != cands[j].eff {
			return cands[i].eff > cands[j].eff
		}
		return cands[i].index < cands[j].index
	})
}
