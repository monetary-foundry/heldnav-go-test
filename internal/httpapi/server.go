package httpapi

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"

	"heldnav-risk-engine/internal/desk"
	"heldnav-risk-engine/internal/risk"
)

type Server struct{}

func NewServer() http.Handler {
	return &Server{}
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

func requireMethod(w http.ResponseWriter, r *http.Request, method string) bool {
	if r.Method != method {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return false
	}
	return true
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path
	switch {
	case path == "/health":
		if requireMethod(w, r, http.MethodGet) {
			writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
		}
	case path == "/v1/markets" || strings.HasPrefix(path, "/v1/markets/"):
		s.markets(w, r, path)
	case path == "/v1/positions" || strings.HasPrefix(path, "/v1/positions/"):
		if strings.HasSuffix(path, "/borrow-check") {
			s.positionBorrowCheck(w, r, path)
		} else {
			s.positions(w, r, path)
		}
	case path == "/v1/borrow-check":
		s.borrowCheck(w, r)
	default:
		writeError(w, http.StatusNotFound, "not found")
	}
}

func (s *Server) markets(w http.ResponseWriter, r *http.Request, path string) {
	if !requireMethod(w, r, http.MethodGet) {
		return
	}
	if path == "/v1/markets" {
		writeJSON(w, http.StatusOK, desk.Markets())
		return
	}
	id := strings.TrimPrefix(path, "/v1/markets/")
	if id == "" || strings.Contains(id, "/") {
		writeError(w, http.StatusNotFound, "not found")
		return
	}
	market, ok := desk.FindMarket(id)
	if !ok {
		writeError(w, http.StatusNotFound, "unknown market")
		return
	}
	writeJSON(w, http.StatusOK, market)
}

func (s *Server) positions(w http.ResponseWriter, r *http.Request, path string) {
	if !requireMethod(w, r, http.MethodGet) {
		return
	}
	if path == "/v1/positions" {
		writeJSON(w, http.StatusOK, desk.Positions())
		return
	}
	id := strings.TrimPrefix(path, "/v1/positions/")
	if id == "" || strings.Contains(id, "/") {
		writeError(w, http.StatusNotFound, "not found")
		return
	}
	position, ok := desk.FindPosition(id)
	if !ok {
		writeError(w, http.StatusNotFound, "unknown position")
		return
	}
	writeJSON(w, http.StatusOK, position)
}

type borrowRequest struct {
	CollateralValue  *int64 `json:"collateral_value"`
	ExistingDebt     *int64 `json:"existing_debt"`
	AdditionalBorrow *int64 `json:"additional_borrow"`
	MaxLTVBPS        *int64 `json:"max_ltv_bps"`
}

func decodeBody(r *http.Request, target any) error {
	defer r.Body.Close()
	decoder := json.NewDecoder(io.LimitReader(r.Body, 1<<20))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return errors.New("invalid JSON body")
	}
	return nil
}

func (s *Server) borrowCheck(w http.ResponseWriter, r *http.Request) {
	if !requireMethod(w, r, http.MethodPost) {
		return
	}
	var request borrowRequest
	if err := decodeBody(r, &request); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if request.CollateralValue == nil || request.ExistingDebt == nil ||
		request.AdditionalBorrow == nil || request.MaxLTVBPS == nil {
		writeError(w, http.StatusBadRequest, "missing required field")
		return
	}
	result, err := risk.EvaluateBorrow(*request.CollateralValue, *request.ExistingDebt,
		*request.AdditionalBorrow, *request.MaxLTVBPS)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (s *Server) positionBorrowCheck(w http.ResponseWriter, r *http.Request, path string) {
	if !requireMethod(w, r, http.MethodPost) {
		return
	}
	const prefix, suffix = "/v1/positions/", "/borrow-check"
	id := strings.TrimSuffix(strings.TrimPrefix(path, prefix), suffix)
	if !strings.HasPrefix(path, prefix) || !strings.HasSuffix(path, suffix) || id == "" || strings.Contains(id, "/") {
		writeError(w, http.StatusNotFound, "not found")
		return
	}
	position, ok := desk.FindPosition(id)
	if !ok {
		writeError(w, http.StatusNotFound, "unknown position")
		return
	}
	market, ok := desk.FindMarket(position.MarketID)
	if !ok {
		writeError(w, http.StatusNotFound, "unknown market")
		return
	}
	var request struct {
		AdditionalBorrow *int64 `json:"additional_borrow"`
	}
	if err := decodeBody(r, &request); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if request.AdditionalBorrow == nil {
		writeError(w, http.StatusBadRequest, "missing additional_borrow")
		return
	}
	result, err := risk.EvaluateBorrow(position.CollateralValue, position.Debt, *request.AdditionalBorrow, market.MaxLTVBPS)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, result)
}
