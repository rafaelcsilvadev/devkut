package controller_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"devkurt/back-end/src/app"
	authcontroller "devkurt/back-end/src/modules/auth/controller"
	authmodel "devkurt/back-end/src/modules/auth/model"
	authservice "devkurt/back-end/src/modules/auth/service"
	"devkurt/back-end/src/modules/auth/token"
	"devkurt/back-end/src/modules/posts/controller"
	"devkurt/back-end/src/modules/posts/model"
	"devkurt/back-end/src/modules/posts/service"
	authfakes "devkurt/back-end/tests/modules/auth/fakes"
	"devkurt/back-end/tests/modules/posts/fakes"
)

var (
	jwtSecret = []byte("test-secret-test-secret-test-secret")
	now       = time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
)

func clock() time.Time { return now }

type harness struct {
	handler http.Handler
	bearer  string
	userID  uuid.UUID
	spy     *feedSpy
}

// feedSpy counts Feed calls so a test can prove the repository was not reached.
type feedSpy struct {
	*fakes.PostRepository
	feedCalls int
}

func (s *feedSpy) Feed(ctx context.Context, viewerID uuid.UUID, after *model.FeedCursor, limit int) ([]model.PostView, error) {
	s.feedCalls++
	return s.PostRepository.Feed(ctx, viewerID, after, limit)
}

// newHarness builds the real router over real services and fake repositories.
// The user "alice" exists and bearer holds a valid token for her.
func newHarness(t *testing.T) harness {
	t.Helper()
	users := authfakes.NewUserRepository()
	user := authmodel.User{ID: uuid.New(), Username: "alice", Email: "alice@example.com", PasswordHash: "h"}
	if err := users.Create(context.Background(), user); err != nil {
		t.Fatalf("seed user: %v", err)
	}
	posts := &feedSpy{PostRepository: fakes.NewPostRepository()}
	posts.SeedUser(user.ID, user.Username)

	authSvc, err := authservice.NewAuthService(users, authfakes.Hasher{}, token.NewIssuer(jwtSecret, clock), clock)
	if err != nil {
		t.Fatalf("new auth service: %v", err)
	}
	pc := controller.NewPostController(service.NewPostService(posts, clock))
	tok, err := token.NewIssuer(jwtSecret, clock).Issue(user.ID)
	if err != nil {
		t.Fatalf("issue token: %v", err)
	}
	h := app.NewRouter(app.Deps{
		Auth:     authcontroller.NewAuthController(authSvc),
		Verifier: token.NewVerifier(jwtSecret, clock),
		Users:    users,
		Routes: map[string]http.Handler{
			"POST /posts": http.HandlerFunc(pc.Create),
			"GET /feed":   http.HandlerFunc(pc.Feed),
		},
	})
	return harness{handler: h, bearer: "Bearer " + tok, userID: user.ID, spy: posts}
}

func (h harness) do(method, path, body, authorization string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if authorization != "" {
		req.Header.Set("Authorization", authorization)
	}
	rec := httptest.NewRecorder()
	h.handler.ServeHTTP(rec, req)
	return rec
}

func (h harness) createPost(t *testing.T, text string) {
	t.Helper()
	body, _ := json.Marshal(map[string]string{"text": text})
	if rec := h.do(http.MethodPost, "/posts", string(body), h.bearer); rec.Code != http.StatusCreated {
		t.Fatalf("seed post status = %d, want 201", rec.Code)
	}
}

func decode(t *testing.T, rec *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &m); err != nil {
		t.Fatalf("decode %q: %v", rec.Body.String(), err)
	}
	return m
}

func errorCode(t *testing.T, rec *httptest.ResponseRecorder) string {
	t.Helper()
	e, _ := decode(t, rec)["error"].(map[string]any)
	code, _ := e["code"].(string)
	return code
}

// POST-01
func TestCreateReturns201WithPostShape(t *testing.T) {
	h := newHarness(t)

	rec := h.do(http.MethodPost, "/posts", `{"text":"  hello world  "}`, h.bearer)

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201; body %s", rec.Code, rec.Body)
	}
	body := decode(t, rec)
	if body["text"] != "hello world" {
		t.Errorf("text = %v, want trimmed", body["text"])
	}
	if _, err := uuid.Parse(body["id"].(string)); err != nil {
		t.Errorf("id = %v, want uuid", body["id"])
	}
	author, _ := body["author"].(map[string]any)
	if author["id"] != h.userID.String() || author["username"] != "alice" {
		t.Errorf("author = %v, want alice/%s", author, h.userID)
	}
	if body["like_count"] != float64(0) || body["liked_by_me"] != false {
		t.Errorf("like_count/liked_by_me = %v/%v, want 0/false", body["like_count"], body["liked_by_me"])
	}
	if _, err := time.Parse(time.RFC3339Nano, body["created_at"].(string)); err != nil {
		t.Errorf("created_at = %v, want RFC3339", body["created_at"])
	}
}

// POST-02
func TestCreateRejectsInvalidTextWith422(t *testing.T) {
	h := newHarness(t)
	cases := map[string]string{
		"missing":          `{}`,
		"empty":            `{"text":""}`,
		"whitespace":       `{"text":"   "}`,
		"281 chars":        `{"text":"` + strings.Repeat("a", 281) + `"}`,
		"raw invalid byte": "{\"text\":\"a\xffb\"}",
		"lone surrogate":   `{"text":"\ud800"}`,
		"zero width only":  `{"text":"\u200b\u200b"}`,
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			rec := h.do(http.MethodPost, "/posts", body, h.bearer)

			if rec.Code != http.StatusUnprocessableEntity {
				t.Fatalf("status = %d, want 422", rec.Code)
			}
			if got := errorCode(t, rec); got != "validation_failed" {
				t.Fatalf("error code = %q, want validation_failed", got)
			}
		})
	}
	feed := decode(t, h.do(http.MethodGet, "/feed", "", h.bearer))
	if posts, _ := feed["posts"].([]any); len(posts) != 0 {
		t.Fatalf("feed has %d posts after rejections, want 0", len(posts))
	}
}

// Edge case: invalid JSON body.
func TestCreateInvalidJSONIs400BadRequest(t *testing.T) {
	h := newHarness(t)

	rec := h.do(http.MethodPost, "/posts", `{"text":`, h.bearer)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rec.Code)
	}
	if got := errorCode(t, rec); got != "bad_request" {
		t.Fatalf("error code = %q, want bad_request", got)
	}
}

// QAH-03: a non-JSON body is refused with 415 and nothing is stored.
func TestCreateNonJSONContentTypeIs415AndStoresNothing(t *testing.T) {
	h := newHarness(t)
	req := httptest.NewRequest(http.MethodPost, "/posts", strings.NewReader(`{"text":"hello"}`))
	req.Header.Set("Content-Type", "text/plain")
	req.Header.Set("Authorization", h.bearer)
	rec := httptest.NewRecorder()

	h.handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnsupportedMediaType {
		t.Fatalf("status = %d, want 415", rec.Code)
	}
	if got := errorCode(t, rec); got != "unsupported_media_type" {
		t.Fatalf("error code = %q, want unsupported_media_type", got)
	}
	feed := h.do(http.MethodGet, "/feed", "", h.bearer)
	if posts, _ := decode(t, feed)["posts"].([]any); len(posts) != 0 {
		t.Fatalf("feed has %d posts, want 0", len(posts))
	}
}

// QAH-03 AC2: a request with no Content-Type is refused with 415 and nothing is stored.
func TestCreateMissingContentTypeIs415AndStoresNothing(t *testing.T) {
	h := newHarness(t)
	req := httptest.NewRequest(http.MethodPost, "/posts", strings.NewReader(`{"text":"hello"}`))
	req.Header.Set("Authorization", h.bearer)
	rec := httptest.NewRecorder()

	h.handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnsupportedMediaType {
		t.Fatalf("status = %d, want 415", rec.Code)
	}
	if got := errorCode(t, rec); got != "unsupported_media_type" {
		t.Fatalf("error code = %q, want unsupported_media_type", got)
	}
	feed := h.do(http.MethodGet, "/feed", "", h.bearer)
	if posts, _ := decode(t, feed)["posts"].([]any); len(posts) != 0 {
		t.Fatalf("feed has %d posts, want 0", len(posts))
	}
}

// POST-03
func TestFeedReturns200WithPostsNewestFirst(t *testing.T) {
	h := newHarness(t)
	h.createPost(t, "first")

	rec := h.do(http.MethodGet, "/feed", "", h.bearer)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	body := decode(t, rec)
	posts, _ := body["posts"].([]any)
	if len(posts) != 1 {
		t.Fatalf("posts = %d, want 1", len(posts))
	}
	first, _ := posts[0].(map[string]any)
	if first["text"] != "first" || first["like_count"] != float64(0) || first["liked_by_me"] != false {
		t.Errorf("post = %v", first)
	}
	if next, present := body["next_cursor"]; !present || next != nil {
		t.Errorf("next_cursor = %v (present %v), want null", next, present)
	}
}

// POST-04 + POST-05: follow next_cursor through two pages.
func TestFeedPagesThroughNextCursor(t *testing.T) {
	h := newHarness(t)
	for i := 0; i < 21; i++ {
		h.createPost(t, "post")
	}

	page1 := decode(t, h.do(http.MethodGet, "/feed", "", h.bearer))
	if n := len(page1["posts"].([]any)); n != 20 {
		t.Fatalf("page 1 has %d posts, want 20", n)
	}
	cursor, _ := page1["next_cursor"].(string)
	if cursor == "" {
		t.Fatal("page 1 next_cursor empty, want a cursor")
	}

	page2 := decode(t, h.do(http.MethodGet, "/feed?cursor="+cursor, "", h.bearer))
	if n := len(page2["posts"].([]any)); n != 1 {
		t.Fatalf("page 2 has %d posts, want 1", n)
	}
	if page2["next_cursor"] != nil {
		t.Fatalf("page 2 next_cursor = %v, want null", page2["next_cursor"])
	}
}

// POST-06
func TestFeedInvalidCursorIs400(t *testing.T) {
	h := newHarness(t)

	rec := h.do(http.MethodGet, "/feed?cursor=not-a-cursor", "", h.bearer)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rec.Code)
	}
	if got := errorCode(t, rec); got != "invalid_cursor" {
		t.Fatalf("error code = %q, want invalid_cursor", got)
	}
}

// INP-05: a cursor over 256 characters is a 400 invalid_cursor.
func TestFeedOverLongCursorIs400(t *testing.T) {
	h := newHarness(t)

	rec := h.do(http.MethodGet, "/feed?cursor="+strings.Repeat("A", 257), "", h.bearer)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rec.Code)
	}
	if got := errorCode(t, rec); got != "invalid_cursor" {
		t.Fatalf("error code = %q, want invalid_cursor", got)
	}
}

// QAH-08: a query string that cannot be parsed is a 400 before the service runs.
func TestFeedMalformedQueryIs400BadRequestAndSkipsRepository(t *testing.T) {
	for _, query := range []string{"?cursor=%zz", "?a=1;b=2"} {
		t.Run(query, func(t *testing.T) {
			h := newHarness(t)

			rec := h.do(http.MethodGet, "/feed"+query, "", h.bearer)

			if rec.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want 400", rec.Code)
			}
			if got := errorCode(t, rec); got != "bad_request" {
				t.Fatalf("error code = %q, want bad_request", got)
			}
			e, _ := decode(t, rec)["error"].(map[string]any)
			if msg := e["message"]; msg != "malformed request" {
				t.Fatalf("message = %v, want %q", msg, "malformed request")
			}
			if h.spy.feedCalls != 0 {
				t.Fatalf("repository Feed called %d times, want 0", h.spy.feedCalls)
			}
		})
	}
}

// QAH-08: valid queries, including unknown parameters and an empty cursor, still serve the first page.
func TestFeedWellFormedQueriesReturnFirstPage(t *testing.T) {
	for _, query := range []string{"", "?x=1", "?cursor="} {
		t.Run("query"+query, func(t *testing.T) {
			h := newHarness(t)
			h.createPost(t, "first")

			rec := h.do(http.MethodGet, "/feed"+query, "", h.bearer)

			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d, want 200", rec.Code)
			}
			if posts, _ := decode(t, rec)["posts"].([]any); len(posts) != 1 {
				t.Fatalf("posts = %d, want 1", len(posts))
			}
		})
	}
}

// QAH-08: repeated cursor parameters keep the first-value behavior, so "a" is an invalid cursor.
func TestFeedRepeatedCursorUsesFirstValue(t *testing.T) {
	h := newHarness(t)

	rec := h.do(http.MethodGet, "/feed?cursor=a&cursor=b", "", h.bearer)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rec.Code)
	}
	if got := errorCode(t, rec); got != "invalid_cursor" {
		t.Fatalf("error code = %q, want invalid_cursor", got)
	}
}

// POST-07: the list is [] on the wire, never null.
func TestFeedEmptyReturnsEmptyListNotNull(t *testing.T) {
	h := newHarness(t)

	rec := h.do(http.MethodGet, "/feed", "", h.bearer)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), `"posts":[]`) {
		t.Fatalf("body = %s, want \"posts\":[]", rec.Body)
	}
}

// AUTH-07 applied to posts: no token, no access.
func TestPostRoutesWithoutTokenAre401(t *testing.T) {
	h := newHarness(t)

	for _, tc := range []struct{ method, path, body string }{
		{http.MethodPost, "/posts", `{"text":"hi"}`},
		{http.MethodGet, "/feed", ""},
	} {
		rec := h.do(tc.method, tc.path, tc.body, "")
		if rec.Code != http.StatusUnauthorized {
			t.Errorf("%s %s status = %d, want 401", tc.method, tc.path, rec.Code)
		}
	}
}
