package server

import (
	"encoding/json"
	"html/template"
	"net/http"

	"github.com/go-chi/chi/v5"

	catalogSvc "github.com/iamyak/snackbox/internal/catalog/service"
	"github.com/iamyak/snackbox/web"
)

type pageData struct {
	Page    string
	Catalog template.JS
}

func shopTemplate(page string) *template.Template {
	return template.Must(template.ParseFS(web.Templates,
		"templates/base_shop.html",
		"templates/styles.html",
		"templates/"+page+".html",
	))
}

func adminTemplate(page string) *template.Template {
	return template.Must(template.ParseFS(web.Templates,
		"templates/base_admin.html",
		"templates/styles.html",
		"templates/"+page+".html",
	))
}

func registerPages(r *chi.Mux, catalog *catalogSvc.Service) {
	catalogJSON, _ := json.Marshal(catalog.List())

	// Customer-facing (Snackbox storefront)
	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		t := shopTemplate("shop")
		t.ExecuteTemplate(w, "base_shop", pageData{Page: "shop", Catalog: template.JS(catalogJSON)})
	})
	r.Get("/orders", func(w http.ResponseWriter, r *http.Request) {
		t := shopTemplate("my_orders")
		t.ExecuteTemplate(w, "base_shop", pageData{Page: "my-orders"})
	})
	r.Get("/wallet", func(w http.ResponseWriter, r *http.Request) {
		t := shopTemplate("me_wallet")
		t.ExecuteTemplate(w, "base_shop", pageData{Page: "wallet"})
	})
	r.Get("/convert", func(w http.ResponseWriter, r *http.Request) {
		t := shopTemplate("me_convert")
		t.ExecuteTemplate(w, "base_shop", pageData{Page: "convert"})
	})
	r.Get("/activity", func(w http.ResponseWriter, r *http.Request) {
		t := shopTemplate("me_activity")
		t.ExecuteTemplate(w, "base_shop", pageData{Page: "activity"})
	})

	// Admin (Busha Business account)
	r.Route("/admin", func(sub chi.Router) {
		sub.Get("/", func(w http.ResponseWriter, r *http.Request) {
			t := adminTemplate("admin")
			t.ExecuteTemplate(w, "base_admin", pageData{Page: "dashboard"})
		})
		sub.Get("/wallet", func(w http.ResponseWriter, r *http.Request) {
			t := adminTemplate("wallet")
			t.ExecuteTemplate(w, "base_admin", pageData{Page: "wallet"})
		})
		sub.Get("/exchange", func(w http.ResponseWriter, r *http.Request) {
			t := adminTemplate("exchange")
			t.ExecuteTemplate(w, "base_admin", pageData{Page: "exchange"})
		})
		sub.Get("/transactions", func(w http.ResponseWriter, r *http.Request) {
			t := adminTemplate("transactions")
			t.ExecuteTemplate(w, "base_admin", pageData{Page: "transactions"})
		})
		sub.Get("/payouts", func(w http.ResponseWriter, r *http.Request) {
			t := adminTemplate("payouts")
			t.ExecuteTemplate(w, "base_admin", pageData{Page: "payouts"})
		})
		sub.Get("/payment-links", func(w http.ResponseWriter, r *http.Request) {
			t := adminTemplate("payment_links")
			t.ExecuteTemplate(w, "base_admin", pageData{Page: "payment-links"})
		})
		sub.Get("/orders", func(w http.ResponseWriter, r *http.Request) {
			t := adminTemplate("orders")
			t.ExecuteTemplate(w, "base_admin", pageData{Page: "orders"})
		})
		sub.Get("/customers", func(w http.ResponseWriter, r *http.Request) {
			t := adminTemplate("customers")
			t.ExecuteTemplate(w, "base_admin", pageData{Page: "customers"})
		})
		sub.Get("/subaccounts", func(w http.ResponseWriter, r *http.Request) {
			t := adminTemplate("subaccounts")
			t.ExecuteTemplate(w, "base_admin", pageData{Page: "subaccounts"})
		})
	})
}
