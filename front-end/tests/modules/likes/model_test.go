package likes_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"testing"
	"time"

	"devkurt/front-end/src/modules/likes"
	"devkurt/front-end/src/shared/apiclient"
	"devkurt/front-end/tests/testutil"
)

const postID = "7b0c1c52-0000-4000-8000-000000000001"

type call func(m *likes.Model, ctx context.Context, token, id string) error

var actions = []struct {
	name   string
	method string
	do     call
}{
	{"Like", http.MethodPut, func(m *likes.Model, ctx context.Context, token, id string) error { return m.Like(ctx, token, id) }},
	{"Unlike", http.MethodDelete, func(m *likes.Model, ctx context.Context, token, id string) error { return m.Unlike(ctx, token, id) }},
}

func fakeLikes(t *testing.T, respond http.HandlerFunc, timeout time.Duration) (*likes.Model, *testutil.FakeAPI) {
	t.Helper()
	api := testutil.NewFakeAPI(t, respond)
	return likes.NewModel(apiclient.New(api.URL(), timeout)), api
}

func TestModel_SendsMethodPathTokenAndNoBody(t *testing.T) {
	for _, a := range actions {
		t.Run(a.name, func(t *testing.T) {
			m, api := fakeLikes(t, func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(200) }, time.Second)
			if err := a.do(m, context.Background(), "tok", postID); err != nil {
				t.Fatalf("%s error = %v", a.name, err)
			}
			c := api.Calls()
			if len(c) != 1 {
				t.Fatalf("calls = %+v, want one", c)
			}
			if c[0].Method != a.method || c[0].Path != "/posts/"+postID+"/like" ||
				c[0].Authorization != "Bearer tok" || c[0].Body != "" {
				t.Errorf("call = %+v, want %s /posts/%s/like with Bearer tok and no body", c[0], a.method, postID)
			}
		})
	}
}

func TestModel_SuccessIgnoresBody(t *testing.T) {
	for _, body := range []string{"", "not json at all", `{"like_count":`} {
		for _, a := range actions {
			t.Run(a.name+"/"+body, func(t *testing.T) {
				m, _ := fakeLikes(t, func(w http.ResponseWriter, _ *http.Request) {
					w.WriteHeader(200)
					_, _ = w.Write([]byte(body))
				}, time.Second)
				if err := a.do(m, context.Background(), "tok", postID); err != nil {
					t.Errorf("error = %v, want nil", err)
				}
			})
		}
	}
}

func TestModel_APIFailureKeepsStatus(t *testing.T) {
	for _, status := range []int{401, 404, 429, 500} {
		for _, a := range actions {
			t.Run(fmt.Sprintf("%s/%d", a.name, status), func(t *testing.T) {
				m, _ := fakeLikes(t, func(w http.ResponseWriter, _ *http.Request) {
					testutil.WriteAPIError(w, status, "x", "boom")
				}, time.Second)
				err := a.do(m, context.Background(), "tok", postID)
				var apiErr *apiclient.APIError
				if !errors.As(err, &apiErr) || apiErr.Status != status {
					t.Errorf("error = %v, want *APIError with status %d", err, status)
				}
			})
		}
	}
}

func TestModel_HangingServerIsUnavailable(t *testing.T) {
	for _, a := range actions {
		t.Run(a.name, func(t *testing.T) {
			release := make(chan struct{})
			t.Cleanup(func() { close(release) })
			m, _ := fakeLikes(t, func(_ http.ResponseWriter, r *http.Request) {
				select {
				case <-release:
				case <-r.Context().Done():
				}
			}, 50*time.Millisecond)
			err := a.do(m, context.Background(), "tok", postID)
			if !errors.Is(err, apiclient.ErrUnavailable) {
				t.Errorf("error = %v, want ErrUnavailable", err)
			}
		})
	}
}
