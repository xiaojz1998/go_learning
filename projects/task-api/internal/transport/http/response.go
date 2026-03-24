package httptransport

import (
	"net/http"

	"github.com/xiaojz1998/go_learning/shared/kit/httputil"
)

func writeOK(w http.ResponseWriter, payload any) {
	httputil.WriteJSON(w, http.StatusOK, map[string]any{
		"ok":   true,
		"data": payload,
	})
}

func writeCreated(w http.ResponseWriter, payload any) {
	httputil.WriteJSON(w, http.StatusCreated, map[string]any{
		"ok":   true,
		"data": payload,
	})
}
