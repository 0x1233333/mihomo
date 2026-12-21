package tunnel

import (
	"testing"

	C "github.com/metacubex/mihomo/constant"
)

type stubProxy struct {
	C.Proxy
	name string
	typ  C.AdapterType
}

func (s *stubProxy) Name() string          { return s.name }
func (s *stubProxy) Type() C.AdapterType   { return s.typ }

func TestAdBlockStatsRecordingAndToggle(t *testing.T) {
	ResetAdBlockStats()
	SetAdBlockEnabled(true)

	rejectDrop := &stubProxy{name: "REJECT-DROP", typ: C.RejectDrop}
	direct := &stubProxy{name: "DIRECT", typ: C.Direct}

	RecordAdBlockMatch(&C.Metadata{Host: "ads.example.com"}, rejectDrop, nil)
	RecordAdBlockMatch(&C.Metadata{Host: "google.com"}, direct, nil)

	st := GetAdBlockStats()
	if !st.Enabled || st.Total != 2 || st.Blocked != 1 {
		t.Fatalf("unexpected stats: %+v", st)
	}
	if len(st.Recent) != 1 || st.Recent[0].Host != "ads.example.com" {
		t.Fatalf("unexpected recent: %+v", st.Recent)
	}

	SetAdBlockEnabled(false)
	if IsAdBlockEnabled() {
		t.Fatalf("expected adblock disabled")
	}
	SetAdBlockEnabled(true)
}
