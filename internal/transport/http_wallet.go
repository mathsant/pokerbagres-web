package transport

import (
	"net/http"
	"strconv"
)

// entriesPage is how many entries come at a time.
const entriesPage = 30

func (s *server) collectRefill(w http.ResponseWriter, r *http.Request) {
	a, ok := s.mustSignIn(w, r)
	if !ok {
		return
	}
	if err := s.Wallets.CollectRefill(r.Context(), a.ID); err != nil {
		s.writeError(w, err)
		return
	}
	s.writeMe(w, r, http.StatusOK, a)
}

func (s *server) listEntries(w http.ResponseWriter, r *http.Request) {
	a, ok := s.mustSignIn(w, r)
	if !ok {
		return
	}
	var before int64
	if v := r.URL.Query().Get("before"); v != "" {
		n, err := strconv.ParseInt(v, 10, 64)
		if err != nil || n <= 0 {
			writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "invalid_request"})
			return
		}
		before = n
	}
	entries, more, err := s.Wallets.Entries(r.Context(), a.ID, before, entriesPage)
	if err != nil {
		s.writeError(w, err)
		return
	}
	resp := WalletEntriesResponse{Entries: make([]WalletEntry, 0, len(entries))}
	for _, e := range entries {
		resp.Entries = append(resp.Entries, WalletEntry{
			Seq: e.Seq, Kind: string(e.Kind), Amount: e.Amount, BalanceAfter: e.BalanceAfter,
			TableName: e.TableName, ResultCode: e.ResultCode, CreatedAt: e.CreatedAt,
		})
	}
	if more {
		resp.NextBefore = &entries[len(entries)-1].Seq
	}
	writeJSON(w, http.StatusOK, resp)
}
