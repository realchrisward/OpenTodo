package httpapi

import (
	"encoding/json"
	"io"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"
)

// OpenSpec change gift-lists: who may mark, the reveal, and that nothing about a
// purchase reaches the person the list is for before it.

type giftEnv struct {
	*shareEnv
	path string
}

// newGiftEnv is alice's list, for herself, with bob viewing and carol editing.
func newGiftEnv(t *testing.T) *giftEnv {
	t.Helper()
	se := newShareEnv(t)
	se.alice.now.Freeze(time.Date(2026, 10, 12, 12, 0, 0, 0, time.Local))
	ge := &giftEnv{shareEnv: se, path: "/api/v1/projects/" + se.project + "/gifts"}
	ge.set(se.alice, true, "2026-12-25", 200, "")
	se.share(se.alice, "bob@example.com", "viewer")
	se.share(se.alice, "carol@example.com", "editor")
	return ge
}

func (ge *giftEnv) set(c *env, active bool, date string, status int, code string) {
	c.t.Helper()
	expect(c.t, c, "PUT", ge.path, map[string]any{"active": active, "reveal_on": date}, status, code)
}

func (ge *giftEnv) read(c *env) map[string]any {
	c.t.Helper()
	resp, out := c.do("GET", ge.path, nil)
	c.mustStatus(resp, 200, out)
	return out
}

func rawBody(c *env, path string) (int, string) {
	c.t.Helper()
	req, _ := http.NewRequest("GET", c.srv.URL+path, nil)
	resp, err := c.client.Do(req)
	if err != nil {
		c.t.Fatal(err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(b)
}

func TestGiftListSettings(t *testing.T) {
	se := newShareEnv(t)
	se.alice.now.Freeze(time.Date(2026, 10, 12, 12, 0, 0, 0, time.Local))
	ge := &giftEnv{shareEnv: se, path: "/api/v1/projects/" + se.project + "/gifts"}
	if out := ge.read(se.alice); out["active"] != false || out["for_me"] != false {
		t.Fatalf("a plain project = %v", out)
	}
	expect(t, se.bob, "GET", ge.path, nil, 404, "not_found")
	ge.set(se.bob, true, "2026-12-25", 404, "not_found")
	for _, bad := range []string{"", "2026-10-12", "2026-10-11", "soon"} {
		ge.set(se.alice, true, bad, 400, "bad_reveal_date")
	}
	ge.set(se.alice, true, "2026-12-25", 200, "")
	ge.set(se.alice, true, "2026-11-01", 200, "") // nobody else is here yet
	se.share(se.alice, "bob@example.com", "admin")
	ge.set(se.bob, false, "", 403, "forbidden")
	ge.set(se.alice, true, "2026-10-20", 409, "reveal_only_later")
	ge.set(se.alice, true, "2026-12-24", 200, "")
	// Removing everyone does not open an earlier date again.
	resp, out := se.alice.do("DELETE", "/api/v1/projects/"+se.project+"/members/"+se.ids["bob"], nil)
	se.alice.mustStatus(resp, 204, out)
	ge.set(se.alice, true, "2026-10-20", 409, "reveal_only_later")
	// Nor does turning it off and on.
	ge.set(se.alice, false, "", 200, "")
	ge.set(se.alice, true, "2026-10-20", 409, "reveal_only_later")
}

func TestGiftListNotOwner(t *testing.T) {
	se := newShareEnv(t)
	se.share(se.alice, "bob@example.com", "admin")
	path := "/api/v1/projects/" + se.project + "/gifts"
	expect(t, se.bob, "PUT", path, map[string]any{"active": true, "reveal_on": "2099-01-01"}, 403, "forbidden")
	expect(t, se.bob, "PUT", path+"/"+se.task, nil, 409, "not_a_gift_list")
}

func TestGiftPurchases(t *testing.T) {
	ge := newGiftEnv(t)
	item := ge.path + "/" + ge.task
	expect(t, ge.bob, "PUT", ge.path+"/nope", nil, 404, "not_found")
	expect(t, ge.bob, "PUT", item, nil, 200, "")
	expect(t, ge.bob, "PUT", item, nil, 200, "") // again: still theirs
	expect(t, ge.carol, "PUT", item, nil, 409, "already_purchased")
	expect(t, ge.carol, "DELETE", item, nil, 403, "forbidden")
	if r := ge.read(ge.carol)["recipient"].(map[string]any); r["name"] != "alice" {
		t.Fatalf("the list is for %v", r)
	}
	got := ge.read(ge.carol)["purchases"].([]any)
	if len(got) != 1 || got[0].(map[string]any)["buyer"].(map[string]any)["name"] != "bob" || got[0].(map[string]any)["mine"] != false {
		t.Fatalf("carol sees %v", got)
	}
	expect(t, ge.alice, "PUT", item, nil, 403, "forbidden")
	expect(t, ge.alice, "DELETE", item, nil, 403, "forbidden")
	// The recipient deletes it: the buyers still know.
	resp, out := ge.alice.do("DELETE", "/api/v1/tasks/"+ge.task, nil)
	if resp.StatusCode >= 300 {
		t.Fatalf("delete %d %v", resp.StatusCode, out)
	}
	if got := ge.read(ge.bob)["purchases"].([]any); len(got) != 1 || got[0].(map[string]any)["title"] != "Milk" {
		t.Fatalf("after the delete bob sees %v", got)
	}
	expect(t, ge.bob, "DELETE", item, nil, 200, "")
	if got := ge.read(ge.bob)["purchases"].([]any); len(got) != 0 {
		t.Fatalf("after taking it back %v", got)
	}
}

func TestGiftReveal(t *testing.T) {
	ge := newGiftEnv(t)
	expect(t, ge.bob, "PUT", ge.path+"/"+ge.task, nil, 200, "")
	hidden := func(when string) {
		t.Helper()
		if out := ge.read(ge.alice); out["hidden"] != true || out["for_me"] != true || len(out["purchases"].([]any)) != 0 {
			t.Fatalf("%s: alice sees %v", when, out)
		}
	}
	hidden("before")
	// Handing the project over does not reveal it.
	resp, out := ge.alice.do("POST", "/api/v1/projects/"+ge.project+"/transfer", map[string]any{"userId": ge.ids["carol"]})
	ge.alice.mustStatus(resp, 200, out)
	hidden("handed over")
	ge.set(ge.carol, false, "", 403, "forbidden")
	ge.set(ge.alice, false, "", 200, "")
	hidden("turned off")
	expect(t, ge.bob, "PUT", ge.path+"/"+ge.task, nil, 409, "not_a_gift_list")
	ge.alice.now.Freeze(time.Date(2026, 12, 24, 23, 59, 0, 0, time.Local))
	hidden("the evening before")
	ge.alice.now.Freeze(time.Date(2026, 12, 25, 0, 0, 0, 0, time.Local))
	out = ge.read(ge.alice)
	if got := out["purchases"].([]any); out["hidden"] != false || len(got) != 1 || got[0].(map[string]any)["buyer"].(map[string]any)["name"] != "bob" {
		t.Fatalf("on the day alice sees %v", out)
	}
}

func TestGiftTwoBuyersAtOnce(t *testing.T) {
	ge := newGiftEnv(t)
	var wg sync.WaitGroup
	status := make([]int, 2)
	for i, c := range []*env{ge.bob, ge.carol} {
		wg.Go(func() {
			req, _ := http.NewRequest("PUT", c.srv.URL+ge.path+"/"+ge.task, strings.NewReader("{}"))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Origin", c.srv.URL)
			resp, err := c.client.Do(req)
			if err != nil {
				t.Error(err)
				return
			}
			resp.Body.Close()
			status[i] = resp.StatusCode
		})
	}
	wg.Wait()
	if !(status[0] == 200 && status[1] == 409) && !(status[0] == 409 && status[1] == 200) {
		t.Fatalf("statuses %v", status)
	}
}

var volatile = regexp.MustCompile(`"(serverTime|server_time|last_seen_at|lastSeenAt|last_used_at|exported_at|exportedAt|generatedAt)":("[^"]*"|\d+)`)

// Everything the recipient can read is byte for byte the same before and after
// a purchase, a removal of it and a second purchase (D3).
func TestGiftSecrecy(t *testing.T) {
	ge := newGiftEnv(t)
	paths := []string{
		ge.path, ge.path + "/" + ge.task,
		"/api/v1/tasks", "/api/v1/tasks/" + ge.task, "/api/v1/tasks/" + ge.task + "/history", "/api/v1/tasks/" + ge.task + "/activity",
		"/api/v1/projects", "/api/v1/projects/" + ge.project, "/api/v1/projects/" + ge.project + "/members", "/api/v1/projects/" + ge.project + "/activity",
		"/api/v1/projects/" + ge.project + "/history", "/api/v1/notifications", "/api/v1/export", "/api/v1/activity", "/api/v1/me/activity", "/api/v1/trash", "/api/v1/me",
	}
	read := func() map[string]string {
		got := map[string]string{}
		for _, p := range paths {
			status, body := rawBody(ge.alice, p)
			got[p] = http.StatusText(status) + " " + volatile.ReplaceAllString(body, "")
		}
		s := syncOnce(ge.alice, "phone", 0, nil)
		delete(s, "serverTime")
		b, _ := json.Marshal(s)
		got["sync"] = string(b)
		return got
	}
	// The stream says when anything changed for alice.
	stream := ge.alice.sync.Notifier().Subscribe(ge.ids["alice"], "tablet")
	defer ge.alice.sync.Notifier().Unsubscribe(stream)
	read()
	before := read()
	reached := 0
	for _, p := range paths {
		if strings.HasPrefix(before[p], "OK ") {
			reached++
		}
	}
	if reached < 10 || !strings.HasPrefix(before["/api/v1/export"], "OK ") || !strings.Contains(before["sync"], "Milk") {
		t.Fatalf("the test reads too little: %d of %d routes answered", reached, len(paths))
	}
	select {
	case <-stream.C():
	default:
	}
	same := func(when string) {
		t.Helper()
		for p, body := range read() {
			if body != before[p] {
				t.Errorf("%s: %s changed for the recipient\n%s\n%s", when, p, before[p], body)
			}
		}
		select {
		case e := <-stream.C():
			t.Errorf("%s: the recipient's event stream carried %v", when, e)
		default:
		}
	}
	expect(t, ge.bob, "PUT", ge.path+"/"+ge.task, nil, 200, "")
	same("bought")
	expect(t, ge.bob, "DELETE", ge.path+"/"+ge.task, nil, 200, "")
	same("taken back")
	expect(t, ge.carol, "PUT", ge.path+"/"+ge.task, nil, 200, "")
	same("bought again")
	// Trying to mark, for a bought item and one that does not exist.
	for _, id := range []string{ge.task, "nope"} {
		expect(t, ge.alice, "PUT", ge.path+"/"+id, nil, 403, "forbidden")
		expect(t, ge.alice, "DELETE", ge.path+"/"+id, nil, 403, "forbidden")
	}
	ge.set(ge.alice, true, "2026-12-01", 409, "reveal_only_later")
}
