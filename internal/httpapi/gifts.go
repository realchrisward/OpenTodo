package httpapi

import (
	"encoding/csv"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/OpenTodoApp/opentodo/internal/gifts"
	opsync "github.com/OpenTodoApp/opentodo/internal/sync"
)

// Gift lists (OpenSpec change gift-lists): the members of a project mark what
// they bought, and the person the list is for sees it from the reveal date on.
// Purchases are server state, never ops, and nothing here signals a change:
// the recipient's devices would hear it. The recipient's answers come from the
// list's settings alone until the reveal (D3).

func (s *Server) registerGiftRoutes(mux *routes) {
	s.gifts = gifts.New(s.sync.DB(), s.now)
	person := signedIn.SessionOnly().DemoDenied()
	mux.handle("GET /api/v1/projects/{id}/gifts", person, s.handleGetGifts)
	mux.handle("PUT /api/v1/projects/{id}/gifts", person, s.handlePutGifts)
	mux.handle("GET /api/v1/projects/{id}/gifts/export", person, s.handleExportGifts)
	mux.handle("PUT /api/v1/projects/{id}/gifts/{taskId}", person, s.handleBuyGift)
	mux.handle("DELETE /api/v1/projects/{id}/gifts/{taskId}", person, s.handleReturnGift)
}

func (s *Server) giftError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, gifts.ErrForbidden):
		writeError(w, http.StatusForbidden, "forbidden", "not allowed on this gift list")
	case errors.Is(err, gifts.ErrNotGiftList):
		writeError(w, http.StatusConflict, "not_a_gift_list", "this project is not a gift list")
	case errors.Is(err, gifts.ErrDate):
		writeError(w, http.StatusBadRequest, "bad_reveal_date", "the reveal date must be after today")
	case errors.Is(err, gifts.ErrEarlier):
		writeError(w, http.StatusConflict, "reveal_only_later", "the reveal date of a shared list only moves later")
	default:
		s.internal(w, err)
	}
}

// giftPurchase is one bought item. Buyer is null once their account is gone.
type giftPurchase struct {
	TaskID    string         `json:"task_id"`
	Title     string         `json:"title"`
	Buyer     *partnerPerson `json:"buyer"`
	Mine      bool           `json:"mine"`
	CreatedAt int64          `json:"created_at"`
}

// giftList is a project's gift list as the caller sees it.
type giftList struct {
	Active   bool   `json:"active"`
	RevealOn string `json:"reveal_on"`
	// ForMe says the caller is the recipient; Hidden that purchases are still
	// secret for them, which is all they learn.
	ForMe     bool           `json:"for_me"`
	Hidden    bool           `json:"hidden"`
	Purchases []giftPurchase `json:"purchases"`
}

// giftProject is the caller's role on the project of the request and its gift
// settings, or answers 404 to someone who is not a member.
func (s *Server) giftProject(w http.ResponseWriter, r *http.Request) (l gifts.List, exists, shared bool, role string, ok bool) {
	pid := r.PathValue("id")
	live, shared, role, err := s.sync.ProjectStatus(r.Context(), userFrom(r.Context()).ID, pid)
	if err != nil {
		s.internal(w, err)
		return l, false, false, "", false
	}
	if !live || role == "" {
		writeError(w, http.StatusNotFound, "not_found", "project not found")
		return l, false, false, "", false
	}
	if l, exists, err = s.gifts.Get(r.Context(), pid); err != nil {
		s.internal(w, err)
		return l, false, false, "", false
	}
	return l, exists, shared, role, true
}

func (s *Server) handleGetGifts(w http.ResponseWriter, r *http.Request) {
	if l, exists, _, _, ok := s.giftProject(w, r); ok {
		s.writeGifts(w, r, l, exists)
	}
}

func (s *Server) writeGifts(w http.ResponseWriter, r *http.Request, l gifts.List, exists bool) {
	uid := userFrom(r.Context()).ID
	out := giftList{Active: l.Active, RevealOn: l.RevealOn, Purchases: []giftPurchase{}}
	if exists {
		today := s.seriesToday(r.Context(), l.RecipientID)
		out.ForMe, out.Hidden = uid == l.RecipientID, l.HiddenFrom(uid, today)
		if !out.Hidden {
			list, err := s.gifts.Purchases(r.Context(), l, uid, today)
			if err != nil {
				s.giftError(w, err)
				return
			}
			for _, p := range list {
				g := giftPurchase{TaskID: p.TaskID, Title: p.Title, Mine: p.BuyerID == uid, CreatedAt: p.CreatedAt}
				if p.BuyerID != "" {
					g.Buyer = &partnerPerson{ID: p.BuyerID, Name: p.BuyerName, AvatarVersion: p.AvatarVersion}
				}
				out.Purchases = append(out.Purchases, g)
			}
		}
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handlePutGifts(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Active   *bool  `json:"active"`
		RevealOn string `json:"reveal_on"`
	}
	if err := readJSON(r, &in); err != nil {
		badBody(w, err)
		return
	}
	if in.Active == nil {
		writeError(w, http.StatusBadRequest, "bad_request", "active is required")
		return
	}
	l, exists, shared, role, ok := s.giftProject(w, r)
	if !ok {
		return
	}
	ctx, uid, pid := r.Context(), userFrom(r.Context()).ID, r.PathValue("id")
	if (exists && uid != l.RecipientID) || (!exists && role != opsync.RoleOwner) {
		s.giftError(w, gifts.ErrForbidden)
		return
	}
	var err error
	switch today := s.seriesToday(ctx, uid); {
	case !*in.Active && exists:
		err = s.gifts.Stop(ctx, pid)
	case !*in.Active:
	case exists:
		err = s.gifts.Resume(ctx, l, in.RevealOn, today, shared)
	default:
		err = s.gifts.Start(ctx, pid, uid, in.RevealOn, today)
	}
	if err != nil {
		s.giftError(w, err)
		return
	}
	if l, exists, err = s.gifts.Get(ctx, pid); err != nil {
		s.internal(w, err)
		return
	}
	s.writeGifts(w, r, l, exists)
}

func (s *Server) handleBuyGift(w http.ResponseWriter, r *http.Request) {
	l, exists, _, _, ok := s.giftProject(w, r)
	if !ok {
		return
	}
	ctx, uid, taskID := r.Context(), userFrom(r.Context()).ID, r.PathValue("taskId")
	// Before looking at the item: the recipient gets one answer for every item.
	if exists && uid == l.RecipientID {
		s.giftError(w, gifts.ErrForbidden)
		return
	}
	if !exists {
		s.giftError(w, gifts.ErrNotGiftList)
		return
	}
	task, err := s.sync.Get(ctx, uid, "task", taskID)
	if err != nil {
		s.internal(w, err)
		return
	}
	if task == nil || task.String("project_id") != l.ProjectID || task.String("deleted_at") != "" {
		writeError(w, http.StatusNotFound, "not_found", "item not found")
		return
	}
	err = s.gifts.Buy(ctx, l, taskID, task.String("title"), uid)
	if errors.Is(err, gifts.ErrBought) {
		s.writeAlreadyBought(w, r, l, taskID)
		return
	}
	if err != nil {
		s.giftError(w, err)
		return
	}
	s.writeGifts(w, r, l, true)
}

// writeAlreadyBought answers a second mark: the list again for the buyer who
// holds it, else 409 with their name.
func (s *Server) writeAlreadyBought(w http.ResponseWriter, r *http.Request, l gifts.List, taskID string) {
	uid, by := userFrom(r.Context()).ID, "someone"
	list, err := s.gifts.Purchases(r.Context(), l, uid, s.seriesToday(r.Context(), l.RecipientID))
	if err != nil {
		s.giftError(w, err)
		return
	}
	for _, p := range list {
		if p.TaskID != taskID {
			continue
		}
		if p.BuyerID == uid {
			s.writeGifts(w, r, l, true)
			return
		}
		if p.BuyerName != "" {
			by = p.BuyerName
		}
	}
	writeError(w, http.StatusConflict, "already_purchased", by+" already marked this as purchased")
}

func (s *Server) handleReturnGift(w http.ResponseWriter, r *http.Request) {
	l, exists, _, _, ok := s.giftProject(w, r)
	if !ok {
		return
	}
	if !exists {
		s.giftError(w, gifts.ErrNotGiftList)
		return
	}
	if err := s.gifts.Return(r.Context(), l, r.PathValue("taskId"), userFrom(r.Context()).ID); err != nil {
		s.giftError(w, err)
		return
	}
	s.writeGifts(w, r, l, true)
}

// handleExportGifts downloads the purchases as CSV.
func (s *Server) handleExportGifts(w http.ResponseWriter, r *http.Request) {
	l, exists, _, _, ok := s.giftProject(w, r)
	if !ok {
		return
	}
	if !exists {
		s.giftError(w, gifts.ErrNotGiftList)
		return
	}
	ctx := r.Context()
	list, err := s.gifts.Purchases(ctx, l, userFrom(ctx).ID, s.seriesToday(ctx, l.RecipientID))
	if err != nil {
		s.giftError(w, err)
		return
	}
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="gifts.csv"`)
	out := csv.NewWriter(w)
	_ = out.Write([]string{"item", "buyer", "date"})
	zone := s.tzLocation(ctx, userFrom(ctx).ID)
	for _, p := range list {
		_ = out.Write([]string{csvText(p.Title), csvText(p.BuyerName), time.UnixMilli(p.CreatedAt).In(zone).Format(time.DateOnly)})
	}
	out.Flush()
}

// csvText keeps a spreadsheet from running a title as a formula.
func csvText(v string) string {
	if v != "" && strings.ContainsRune("=+-@\t\r", rune(v[0])) {
		return "'" + v
	}
	return v
}
