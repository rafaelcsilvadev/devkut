package controller_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"

	"devkurt/back-end/src/app"
	authcontroller "devkurt/back-end/src/modules/auth/controller"
	authmodel "devkurt/back-end/src/modules/auth/model"
	authservice "devkurt/back-end/src/modules/auth/service"
	"devkurt/back-end/src/modules/auth/token"
	"devkurt/back-end/src/modules/likes/controller"
	"devkurt/back-end/src/modules/likes/service"
	authfakes "devkurt/back-end/tests/modules/auth/fakes"
	"devkurt/back-end/tests/modules/likes/fakes"
)

var (
	jwtSecret = []byte("test-secret-test-secret-test-secret")
	now       = time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
)

func clock() time.Time { return now }

type harness struct {
	handler http.Handler
	bearer  string
	postID  uuid.UUID
}

// newHarness builds the real router over the real like service and a fake
// repository. User "alice" exists with a valid token; postID is a likeable post.
func newHarness(t *testing.T) harness {
	t.Helper()
	users := authfakes.NewUserRepository()
	user := authmodel.User{ID: uuid.New(), Username: "alice", Email: "alice@example.com", PasswordHash: "h"}
	if err := users.Create(context.Background(), user); err != nil {
		t.Fatalf("seed user: %v", err)
	}
	likes := fakes.NewLikeRepository()
	postID := uuid.New()
	likes.SeedPost(postID)

	authSvc, err := authservice.NewAuthService(users, authfakes.Hasher{}, token.NewIssuer(jwtSecret, clock), clock)
	if err != nil {
		t.Fatalf("new auth service: %v", err)
	}
	lc := controller.NewLikeController(service.NewLikeService(likes))
	tok, err := token.NewIssuer(jwtSecret, clock).Issue(user.ID)
	if err != nil {
		t.Fatalf("issue token: %v", err)
	}
	h := app.NewRouter(app.Deps{
		Auth:     authcontroller.NewAuthController(authSvc),
		Verifier: token.NewVerifier(jwtSecret, clock),
		Users:    users,
		Routes: map[string]http.Handler{
			"PUT /posts/{id}/like":    http.HandlerFunc(lc.Like),
			"DELETE /posts/{id}/like": http.HandlerFunc(lc.Unlike),
		},
	})
	return harness{handler: h, bearer: "Bearer " + tok, postID: postID}
}

func (h harness) do(method, path, authorization string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, nil)
	if authorization != "" {
		req.Header.Set("Authorization", authorization)
	}
	rec := httptest.NewRecorder()
	h.handler.ServeHTTP(rec, req)
	return rec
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

func assertState(t *testing.T, rec *httptest.ResponseRecorder, count float64, liked bool) {
	t.Helper()
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body %s", rec.Code, rec.Body)
	}
	body := decode(t, rec)
	if body["like_count"] != count {
		t.Errorf("like_count = %v, want %v", body["like_count"], count)
	}
	if body["liked_by_me"] != liked {
		t.Errorf("liked_by_me = %v, want %v", body["liked_by_me"], liked)
	}
}

// LIKE-01
func TestPutLikesPostAndReturnsState(t *testing.T) {
	h := newHarness(t)

	rec := h.do(http.MethodPut, "/posts/"+h.postID.String()+"/like", h.bearer)

	assertState(t, rec, 1, true)
}

// LIKE-02
func TestRepeatedPutKeepsCountAtOne(t *testing.T) {
	h := newHarness(t)
	path := "/posts/" + h.postID.String() + "/like"
	h.do(http.MethodPut, path, h.bearer)

	rec := h.do(http.MethodPut, path, h.bearer)

	assertState(t, rec, 1, true)
}

// LIKE-03
func TestDeleteRemovesLike(t *testing.T) {
	h := newHarness(t)
	path := "/posts/" + h.postID.String() + "/like"
	h.do(http.MethodPut, path, h.bearer)

	rec := h.do(http.MethodDelete, path, h.bearer)

	assertState(t, rec, 0, false)
}

// LIKE-03
func TestDeleteWithoutLikeReturns200(t *testing.T) {
	h := newHarness(t)

	rec := h.do(http.MethodDelete, "/posts/"+h.postID.String()+"/like", h.bearer)

	assertState(t, rec, 0, false)
}

// LIKE-04
func TestUnknownPostReturns404PostNotFound(t *testing.T) {
	for _, method := range []string{http.MethodPut, http.MethodDelete} {
		t.Run(method, func(t *testing.T) {
			h := newHarness(t)

			rec := h.do(method, "/posts/"+uuid.NewString()+"/like", h.bearer)

			if rec.Code != http.StatusNotFound {
				t.Fatalf("status = %d, want 404; body %s", rec.Code, rec.Body)
			}
			if got := errorCode(t, rec); got != "post_not_found" {
				t.Errorf("error code = %q, want post_not_found", got)
			}
		})
	}
}

// Edge case: invalid UUID
func TestInvalidUUIDReturns404PostNotFound(t *testing.T) {
	for _, method := range []string{http.MethodPut, http.MethodDelete} {
		t.Run(method, func(t *testing.T) {
			h := newHarness(t)

			rec := h.do(method, "/posts/not-a-uuid/like", h.bearer)

			if rec.Code != http.StatusNotFound {
				t.Fatalf("status = %d, want 404; body %s", rec.Code, rec.Body)
			}
			if got := errorCode(t, rec); got != "post_not_found" {
				t.Errorf("error code = %q, want post_not_found", got)
			}
		})
	}
}

// Done-when: 401 without token
func TestWithoutTokenReturns401(t *testing.T) {
	for _, method := range []string{http.MethodPut, http.MethodDelete} {
		t.Run(method, func(t *testing.T) {
			h := newHarness(t)

			rec := h.do(method, "/posts/"+h.postID.String()+"/like", "")

			if rec.Code != http.StatusUnauthorized {
				t.Fatalf("status = %d, want 401; body %s", rec.Code, rec.Body)
			}
		})
	}
}
