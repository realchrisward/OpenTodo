package gifts

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/OpenTodoApp/opentodo/internal/store"
	"github.com/OpenTodoApp/opentodo/internal/store/storetest"
)

func TestAccountsAndRestart(t *testing.T) {
	ctx := context.Background()
	db, err := storetest.OpenDir(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	for _, u := range []string{"ana", "ben"} {
		if _, err := db.Exec(`INSERT INTO users(id,email,password_hash,created_at) VALUES(?,?,'x',1)`, u, u+"@example.com"); err != nil {
			t.Fatal(err)
		}
	}
	s := New(db, time.Now)
	if err := s.Start(ctx, "p", "ana", "2026-12-25", "2026-10-12"); err != nil {
		t.Fatal(err)
	}
	if err := s.Start(ctx, "p", "ben", "2026-12-25", "2026-10-12"); !errors.Is(err, ErrForbidden) {
		t.Fatalf("a second recipient: %v", err)
	}
	l, _, _ := s.Get(ctx, "p")
	if err := s.Buy(ctx, l, "t", "Socks", "ana"); !errors.Is(err, ErrForbidden) {
		t.Fatalf("the recipient buys: %v", err)
	}
	if err := s.Buy(ctx, l, "t", "Socks", "ben"); err != nil {
		t.Fatal(err)
	}
	// Opening the database again keeps the rows.
	if err := store.Migrate(ctx, db); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Purchases(ctx, l, "ana", "2026-12-24"); !errors.Is(err, ErrForbidden) {
		t.Fatalf("the recipient reads early: %v", err)
	}
	// The buyer's account goes: the purchase stays, without a name.
	if _, err := db.Exec(`DELETE FROM users WHERE id = 'ben'`); err != nil {
		t.Fatal(err)
	}
	got, err := s.Purchases(ctx, l, "ana", "2026-12-25")
	if err != nil || len(got) != 1 || got[0].BuyerID != "" || got[0].BuyerName != "" || got[0].Title != "Socks" {
		t.Fatalf("after the buyer left: %v %v", got, err)
	}
	// The recipient's account goes: so does the list.
	if _, err := db.Exec(`DELETE FROM users WHERE id = 'ana'`); err != nil {
		t.Fatal(err)
	}
	var n int
	if err := db.QueryRow(`SELECT (SELECT COUNT(*) FROM gift_lists) + (SELECT COUNT(*) FROM gift_purchases)`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("%d rows left, %v", n, err)
	}
}
