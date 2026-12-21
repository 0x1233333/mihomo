package route

import (
	"github.com/metacubex/chi/render"
	"github.com/metacubex/http"
	"github.com/metacubex/mihomo/tunnel"
)

func adblockStatsHandler(w http.ResponseWriter, r *http.Request) {
	render.JSON(w, r, tunnel.GetAdBlockStats())
}

type adblockToggleReq struct {
	Enabled bool `json:"enabled"`
}

func adblockToggleHandler(w http.ResponseWriter, r *http.Request) {
	req := adblockToggleReq{}
	if err := render.DecodeJSON(r.Body, &req); err != nil {
		render.Status(r, http.StatusBadRequest)
		render.JSON(w, r, ErrBadRequest)
		return
	}
	tunnel.SetAdBlockEnabled(req.Enabled)
	render.JSON(w, r, tunnel.GetAdBlockStats())
}
