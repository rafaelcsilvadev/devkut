package auth

import (
	"net/http"
	"strings"

	"devkurt/front-end/src/shared/apiclient"
	"devkurt/front-end/src/shared/errorpage"
	"devkurt/front-end/src/shared/httpx"
	"devkurt/front-end/src/shared/session"
)

func (h *Handler) loginPage(w http.ResponseWriter, r *http.Request) {
	if h.redirectIfSignedIn(w, r) {
		return
	}
	vm := LoginVM{Registered: r.URL.Query().Get("registered") == "1"}
	httpx.Render(w, r, http.StatusOK, LoginPage(vm))
}

func (h *Handler) login(w http.ResponseWriter, r *http.Request) {
	if !h.readForm(w, r) {
		return
	}
	in := LoginInput{
		Email:    strings.TrimSpace(r.PostFormValue("email")),
		Password: r.PostFormValue("password"),
	}
	vm := LoginVM{Email: in.Email}

	if errs := ValidateLogin(in); len(errs) > 0 {
		vm.Errors = errs
		httpx.Render(w, r, http.StatusUnprocessableEntity, LoginPage(vm))
		return
	}

	ctx := apiclient.WithClientIP(r.Context(), apiclient.ClientIP(r))
	token, err := h.model.Login(ctx, in)
	if err != nil {
		alert, handled := AlertForError(err)
		if !handled {
			errorpage.Fail(w, r, err)
			return
		}
		vm.AlertKey = alert.Key
		vm.AlertSeconds = alert.RetryAfter
		httpx.Render(w, r, alert.Status, LoginPage(vm))
		return
	}
	h.session.Set(w, token)
	session.Redirect(w, r, "/")
}
