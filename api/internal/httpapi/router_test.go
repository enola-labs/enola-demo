package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/shopfront/api/internal/domain"
	"github.com/shopfront/api/internal/service"
	"github.com/shopfront/api/internal/store"
)

func newServer(t *testing.T) (*httptest.Server, string) {
	t.Helper()
	db := store.NewMemory()
	store.Seed(db)
	srv := httptest.NewServer(NewRouter(service.New(db)))
	t.Cleanup(srv.Close)

	resp, err := http.Post(srv.URL+"/api/v1/auth/login", "application/json", strings.NewReader(`{"email":"ada@example.com"}`))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var s domain.Session
	if err := json.NewDecoder(resp.Body).Decode(&s); err != nil {
		t.Fatal(err)
	}
	return srv, s.Token
}

func do(t *testing.T, srv *httptest.Server, token, method, path, body string) *http.Response {
	t.Helper()
	req, _ := http.NewRequest(method, srv.URL+path, strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { resp.Body.Close() })
	return resp
}

func TestCheckout(t *testing.T) {
	srv, token := newServer(t)
	if got := do(t, srv, token, "POST", "/api/v1/cart/items", `{"productId":"p_1","quantity":2}`).StatusCode; got != 200 {
		t.Fatalf("add to cart: %d", got)
	}
	resp := do(t, srv, token, "POST", "/api/v1/orders", "")
	if resp.StatusCode != 201 {
		t.Fatalf("place order: %d", resp.StatusCode)
	}
	var o domain.Order
	_ = json.NewDecoder(resp.Body).Decode(&o)
	if o.TotalCents != 4980 {
		t.Fatalf("total = %d, want 4980", o.TotalCents)
	}
	if got := do(t, srv, token, "GET", "/api/v1/orders/"+o.ID, "").StatusCode; got != 200 {
		t.Fatalf("get order: %d", got)
	}
}

func TestRequiresSession(t *testing.T) {
	srv, _ := newServer(t)
	if got := do(t, srv, "nope", "GET", "/api/v1/products", "").StatusCode; got != 401 {
		t.Fatalf("status = %d, want 401", got)
	}
}
