// Package gifts stores gift lists (OpenSpec change gift-lists): the projects
// that are one, whom each is for, and what was bought. It is server state like
// project membership, never ops, and the only package that reads the two
// tables: a purchase leaves it only through Purchases, which refuses the
// recipient before the reveal date without looking at what was bought.
package gifts

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/OpenTodoApp/opentodo/internal/store"
)

// Errors callers turn into their own codes.
var (
	ErrNotGiftList = errors.New("this project is not a gift list")
	ErrForbidden   = errors.New("not allowed on this gift list")
	ErrDate        = errors.New("the reveal date must be after today")
	ErrEarlier     = errors.New("the reveal date of a shared list only moves later")
	ErrBought      = errors.New("already marked as purchased")
)

// List is a project's gift settings.
type List struct {
	ProjectID, RecipientID, RecipientName, RevealOn string

	Active bool
}

// HiddenFrom reports whether purchases are still secret for userID. today is
// the recipient's day.
func (l List) HiddenFrom(userID, today string) bool {
	return userID == l.RecipientID && today < l.RevealOn
}

// Purchase is one item someone bought. BuyerID is empty once the buyer's
// account is gone.
type Purchase struct {
	TaskID, Title, BuyerID, BuyerName string

	AvatarVersion, CreatedAt int64
}

// Service reads and writes the two tables.
type Service struct {
	db  *sql.DB
	now func() time.Time
}

// New returns a Service on the server database.
func New(db *sql.DB, now func() time.Time) *Service { return &Service{db: db, now: now} }

// Get is the project's gift settings; ok is false for one that never was a
// gift list.
func (s *Service) Get(ctx context.Context, projectID string) (l List, ok bool, err error) {
	err = s.db.QueryRowContext(ctx, `SELECT g.project_id, g.recipient_id, COALESCE(NULLIF(u.name,''),u.email), g.reveal_on, g.active
		FROM gift_lists g JOIN users u ON u.id = g.recipient_id WHERE g.project_id = ?`, projectID).
		Scan(&l.ProjectID, &l.RecipientID, &l.RecipientName, &l.RevealOn, &l.Active)
	if errors.Is(err, sql.ErrNoRows) {
		return List{}, false, nil
	}
	return l, err == nil, err
}

// Start makes a project a gift list for its owner. The caller has checked that
// ownerID owns it; today is their day.
func (s *Service) Start(ctx context.Context, projectID, ownerID, revealOn, today string) error {
	if !validDate(revealOn) || revealOn <= today {
		return ErrDate
	}
	res, err := s.db.ExecContext(ctx, `INSERT INTO gift_lists(project_id, recipient_id, reveal_on, active, created_at)
		VALUES(?,?,?,1,?) ON CONFLICT DO NOTHING`, projectID, ownerID, revealOn, s.now().UnixMilli())
	return changed(res, err, ErrForbidden)
}

// Resume turns the recipient's list on with a reveal date after today. Once
// the project was shared the date only moves later (D4), whether or not
// anything was bought.
func (s *Service) Resume(ctx context.Context, l List, revealOn, today string, shared bool) error {
	if !validDate(revealOn) || (revealOn <= today && revealOn != l.RevealOn) {
		return ErrDate
	}
	res, err := s.db.ExecContext(ctx, `UPDATE gift_lists SET active = 1, reveal_on = ?1
		WHERE project_id = ?2 AND (?3 = 0 OR reveal_on <= ?1)`, revealOn, l.ProjectID, shared)
	return changed(res, err, ErrEarlier)
}

// Stop turns the list off and keeps its date: purchases stay hidden from the
// recipient until then.
func (s *Service) Stop(ctx context.Context, projectID string) error {
	_, err := s.db.ExecContext(ctx, `UPDATE gift_lists SET active = 0 WHERE project_id = ?`, projectID)
	return err
}

// Buy marks an item. The primary key lets one of two buyers succeed.
func (s *Service) Buy(ctx context.Context, l List, taskID, title, buyerID string) error {
	if buyerID == l.RecipientID {
		return ErrForbidden
	}
	if !l.Active {
		return ErrNotGiftList
	}
	res, err := s.db.ExecContext(ctx, `INSERT INTO gift_purchases(project_id, task_id, title, buyer_id, created_at)
		VALUES(?,?,?,?,?) ON CONFLICT DO NOTHING`, l.ProjectID, taskID, title, buyerID, s.now().UnixMilli())
	return changed(res, err, ErrBought)
}

// Return takes the buyer's own mark back. A mark that is not there is fine.
func (s *Service) Return(ctx context.Context, l List, taskID, buyerID string) error {
	if buyerID == l.RecipientID {
		return ErrForbidden
	}
	var buyer sql.NullString
	err := s.db.QueryRowContext(ctx, `SELECT buyer_id FROM gift_purchases WHERE project_id = ? AND task_id = ?`, l.ProjectID, taskID).Scan(&buyer)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	if buyer.String != buyerID {
		return ErrForbidden
	}
	_, err = s.db.ExecContext(ctx, `DELETE FROM gift_purchases WHERE project_id = ? AND task_id = ? AND buyer_id = ?`, l.ProjectID, taskID, buyerID)
	return err
}

// Purchases is what was bought, oldest first. It answers ErrForbidden to the
// recipient before the reveal, before reading anything.
func (s *Service) Purchases(ctx context.Context, l List, readerID, today string) ([]Purchase, error) {
	if l.HiddenFrom(readerID, today) {
		return nil, ErrForbidden
	}
	return store.AppendRows(ctx, s.db, []Purchase{}, func(row store.Scanner) (Purchase, error) {
		var p Purchase
		err := row.Scan(&p.TaskID, &p.Title, &p.BuyerID, &p.BuyerName, &p.AvatarVersion, &p.CreatedAt)
		return p, err
	}, `SELECT g.task_id, g.title, COALESCE(g.buyer_id,''), COALESCE(NULLIF(u.name,''),u.email,''), COALESCE(up.avatar_version,0), g.created_at
		FROM gift_purchases g LEFT JOIN users u ON u.id = g.buyer_id LEFT JOIN user_profiles up ON up.user_id = g.buyer_id
		WHERE g.project_id = ? ORDER BY g.created_at, g.task_id`, l.ProjectID)
}

func validDate(d string) bool {
	_, err := time.Parse(time.DateOnly, d)
	return err == nil
}

// changed answers none when a statement that should change one row changed none.
func changed(res sql.Result, err, none error) error {
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err != nil || n > 0 {
		return err
	}
	return none
}
