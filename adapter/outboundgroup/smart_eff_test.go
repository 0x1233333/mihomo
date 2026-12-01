package outboundgroup

import "testing"

func TestSmartDelayFactorAndEffOrdering(t *testing.T) {
	// 1. 慢老节点 (313ms, w=0.85) 应被 低延迟冷启动节点 (117ms, base=0.65) 压过
	slowOldEff := 0.85 * smartDelayFactor(313)
	fastColdEff := 0.65 * smartDelayFactor(117)
	if fastColdEff <= slowOldEff {
		t.Fatalf("expected fast cold-start (%.4f) > slow old (%.4f)", fastColdEff, slowOldEff)
	}

	// 2. 优质快老节点 (150ms, w=0.85) 仍应压过 低延迟冷启动节点 (117ms, base=0.65)
	fastOldEff := 0.85 * smartDelayFactor(150)
	if fastOldEff <= fastColdEff {
		t.Fatalf("expected fast old (%.4f) > fast cold-start (%.4f)", fastOldEff, fastColdEff)
	}

	// 3. 排序验证：慢老节点排在原序 index=0，仍会被快冷启动节点 index=1 超越
	cands := []candidateEff{
		{eff: slowOldEff, index: 0},
		{eff: fastColdEff, index: 1},
	}
	sortCandidatesByEff(cands)
	if cands[0].index != 1 {
		t.Fatalf("expected fast cold-start (index=1) first, got index=%d", cands[0].index)
	}

	// 4. 死区验证：相差 ≤5% 时保持原序（避免抖动）
	tieCands := []candidateEff{
		{eff: 0.50, index: 0},
		{eff: 0.52, index: 1}, // 0.50 >= 0.52 * 0.95 (0.494)
	}
	sortCandidatesByEff(tieCands)
	if tieCands[0].index != 0 {
		t.Fatalf("expected tie dead-zone to preserve index=0, got index=%d", tieCands[0].index)
	}
}
