package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/iamyak/snackbox/internal/busha"
	"github.com/iamyak/snackbox/internal/customer/service"
	"github.com/iamyak/snackbox/internal/customer/types"
)

const cookieName = "sb_customer"

var errNotSignedIn = errors.New("not signed in")

type Handler struct{ svc *service.Service }

func NewHandler(svc *service.Service) *Handler { return &Handler{svc: svc} }

func (h *Handler) HandleSignIn() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var in types.SignInRequest
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
			return
		}
		profile, err := h.svc.SignIn(r.Context(), in)
		if err != nil {
			writeErr(w, err)
			return
		}
		http.SetCookie(w, &http.Cookie{
			Name:     cookieName,
			Value:    profile.ID,
			Path:     "/",
			HttpOnly: true,
			SameSite: http.SameSiteLaxMode,
			MaxAge:   60 * 60 * 24 * 30,
		})
		writeJSON(w, http.StatusOK, profile)
	}
}

func (h *Handler) HandleMe() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := currentID(r)
		if !ok {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": errNotSignedIn.Error()})
			return
		}
		profile, err := h.svc.Get(r.Context(), id)
		if err != nil {
			writeErr(w, err)
			return
		}
		writeJSON(w, http.StatusOK, profile)
	}
}

func (h *Handler) HandleSignOut() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		http.SetCookie(w, &http.Cookie{Name: cookieName, Value: "", Path: "/", HttpOnly: true, MaxAge: -1})
		writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
	}
}

func (h *Handler) HandleWallet() http.HandlerFunc {
	return h.scoped(func(ctx httpCtx, id string) (any, error) {
		return h.svc.Wallet(ctx.r.Context(), id)
	})
}

func (h *Handler) HandleAccounts() http.HandlerFunc {
	return h.scoped(func(ctx httpCtx, id string) (any, error) {
		return h.svc.Accounts(ctx.r.Context(), id)
	})
}

func (h *Handler) HandleTransactions() http.HandlerFunc {
	return h.scoped(func(ctx httpCtx, id string) (any, error) {
		return h.svc.Transactions(ctx.r.Context(), id)
	})
}

func (h *Handler) HandleRate() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if _, ok := currentID(r); !ok {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": errNotSignedIn.Error()})
			return
		}
		q := r.URL.Query()
		rate, err := h.svc.Rate(r.Context(), q.Get("base"), q.Get("counter"))
		if err != nil {
			writeErr(w, err)
			return
		}
		writeJSON(w, http.StatusOK, rate)
	}
}

func (h *Handler) HandlePreview() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if _, ok := currentID(r); !ok {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": errNotSignedIn.Error()})
			return
		}
		var in types.PreviewRequest
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
			return
		}
		preview, err := h.svc.Preview(r.Context(), in)
		if err != nil {
			writeErr(w, err)
			return
		}
		writeJSON(w, http.StatusOK, preview)
	}
}

func (h *Handler) HandleConvert() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := currentID(r)
		if !ok {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": errNotSignedIn.Error()})
			return
		}
		var in types.PreviewRequest
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
			return
		}
		res, err := h.svc.Convert(r.Context(), id, in)
		if err != nil {
			writeErr(w, err)
			return
		}
		writeJSON(w, http.StatusCreated, res)
	}
}

// scoped wraps a handler that needs the signed-in customer id.
type httpCtx struct{ r *http.Request }

func (h *Handler) scoped(fn func(httpCtx, string) (any, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := currentID(r)
		if !ok {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": errNotSignedIn.Error()})
			return
		}
		out, err := fn(httpCtx{r: r}, id)
		if err != nil {
			writeErr(w, err)
			return
		}
		writeJSON(w, http.StatusOK, out)
	}
}

func currentID(r *http.Request) (string, bool) {
	c, err := r.Cookie(cookieName)
	if err != nil || c.Value == "" {
		return "", false
	}
	return c.Value, true
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, err error) {
	var ae *busha.APIError
	if errors.As(err, &ae) {
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": ae.Message})
		return
	}
	writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
}
