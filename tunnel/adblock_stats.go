package tunnel

import (
	"strings"
	"sync"
	"sync/atomic"
	"time"

	C "github.com/metacubex/mihomo/constant"
)

const adBlockRecentCap = 100

// AdBlockEvent 记录单条被拦截的广告/追踪请求（固定环形缓冲，总内存 < 16 KB）。
type AdBlockEvent struct {
	Host string `json:"host"`
	Rule string `json:"rule"`
	Time string `json:"time"`
}

// AdBlockStatsSnapshot 是 GET /adblock/stats 的轻量 JSON 返回结构。
type AdBlockStatsSnapshot struct {
	Enabled bool           `json:"enabled"`
	Total   int64          `json:"total"`
	Blocked int64          `json:"blocked"`
	Ratio   float64        `json:"ratio"`
	Recent  []AdBlockEvent `json:"recent"`
}

var (
	adBlockEnabled atomic.Bool
	adBlockTotal   atomic.Int64
	adBlockBlocked atomic.Int64

	adBlockMu     sync.Mutex
	adBlockRecent = make([]AdBlockEvent, 0, adBlockRecentCap)
)

func init() {
	adBlockEnabled.Store(true)
}

func IsAdBlockEnabled() bool {
	return adBlockEnabled.Load()
}

func SetAdBlockEnabled(v bool) {
	adBlockEnabled.Store(v)
}

func ResetAdBlockStats() {
	adBlockTotal.Store(0)
	adBlockBlocked.Store(0)
	adBlockMu.Lock()
	adBlockRecent = adBlockRecent[:0]
	adBlockMu.Unlock()
}

// RecordAdBlockMatch 在 tunnel.match 命中规则时做零漏记原子统计。
func RecordAdBlockMatch(metadata *C.Metadata, adapter C.Proxy, rule C.Rule) {
	adBlockTotal.Add(1)
	if adapter == nil {
		return
	}
	isRejected := adapter.Type() == C.Reject || adapter.Type() == C.RejectDrop
	ruleName := ""
	if rule != nil {
		ruleName = rule.Payload()
		if ruleName == "" {
			ruleName = rule.RuleType().String()
		}
		if strings.EqualFold(ruleName, "smart-adblock") {
			isRejected = true
		}
	}
	if !isRejected {
		return
	}
	adBlockBlocked.Add(1)
	host := "unknown"
	if metadata != nil {
		if metadata.Host != "" {
			host = metadata.Host
		} else if metadata.DstIP.IsValid() {
			host = metadata.DstIP.String()
		}
	}
	if ruleName == "" {
		ruleName = adapter.Name()
	}
	ev := AdBlockEvent{
		Host: host,
		Rule: ruleName,
		Time: time.Now().Format("15:04:05"),
	}
	adBlockMu.Lock()
	if len(adBlockRecent) >= adBlockRecentCap {
		copy(adBlockRecent[1:], adBlockRecent[:adBlockRecentCap-1])
		adBlockRecent[0] = ev
	} else {
		adBlockRecent = append(adBlockRecent, AdBlockEvent{})
		copy(adBlockRecent[1:], adBlockRecent[:len(adBlockRecent)-1])
		adBlockRecent[0] = ev
	}
	adBlockMu.Unlock()
}

func GetAdBlockStats() AdBlockStatsSnapshot {
	total := adBlockTotal.Load()
	blocked := adBlockBlocked.Load()
	ratio := 0.0
	if total > 0 {
		ratio = float64(blocked) * 100.0 / float64(total)
	}
	adBlockMu.Lock()
	recent := make([]AdBlockEvent, len(adBlockRecent))
	copy(recent, adBlockRecent)
	adBlockMu.Unlock()
	return AdBlockStatsSnapshot{
		Enabled: adBlockEnabled.Load(),
		Total:   total,
		Blocked: blocked,
		Ratio:   ratio,
		Recent:  recent,
	}
}
