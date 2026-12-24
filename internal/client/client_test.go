package client

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func newTestServer(t *testing.T, handler http.HandlerFunc) *Client {
	t.Helper()
	// Wrap the handler with a Basic-Auth assertion so a regression that
	// stopped sending the Authorization header would be caught.
	wrapped := func(w http.ResponseWriter, r *http.Request) {
		user, pass, ok := r.BasicAuth()
		if !ok || user != "u" || pass != "p" {
			t.Errorf("missing or wrong basic auth: ok=%v user=%q", ok, user)
			http.Error(w, "auth", http.StatusUnauthorized)
			return
		}
		handler(w, r)
	}
	srv := httptest.NewServer(http.HandlerFunc(wrapped))
	t.Cleanup(srv.Close)
	c, err := New(Config{Host: srv.URL, Username: "u", Password: "p"})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return c
}

func TestListAddSetRemove(t *testing.T) {
	store := map[string]Object{
		"*1": {".id": "*1", "address": "10.0.0.1/24", "interface": "ether1", "disabled": "false"},
	}
	c := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		path := strings.TrimPrefix(r.URL.Path, "/rest/")
		w.Header().Set("Content-Type", "application/json")
		switch r.Method {
		case http.MethodGet:
			if path == "ip/address" {
				out := []Object{}
				for _, v := range store {
					out = append(out, v)
				}
				_ = json.NewEncoder(w).Encode(out)
				return
			}
			id := strings.TrimPrefix(path, "ip/address/")
			if obj, ok := store[id]; ok {
				_ = json.NewEncoder(w).Encode(obj)
				return
			}
			w.WriteHeader(http.StatusNotFound)
			_ = json.NewEncoder(w).Encode(APIError{Code: 404, Message: "Not Found"})
		case http.MethodPut:
			body, _ := io.ReadAll(r.Body)
			var in Object
			if err := json.Unmarshal(body, &in); err != nil {
				t.Errorf("PUT body: %v", err)
			}
			in[".id"] = "*2"
			store["*2"] = in
			_ = json.NewEncoder(w).Encode(in)
		case http.MethodPatch:
			id := strings.TrimPrefix(path, "ip/address/")
			body, _ := io.ReadAll(r.Body)
			var in Object
			if err := json.Unmarshal(body, &in); err != nil {
				t.Errorf("PATCH body: %v", err)
			}
			obj := store[id]
			for k, v := range in {
				obj[k] = v
			}
			store[id] = obj
			_ = json.NewEncoder(w).Encode(obj)
		case http.MethodDelete:
			id := strings.TrimPrefix(path, "ip/address/")
			if _, ok := store[id]; !ok {
				w.WriteHeader(http.StatusNotFound)
				_ = json.NewEncoder(w).Encode(APIError{Code: 404, Message: "Not Found"})
				return
			}
			delete(store, id)
			w.WriteHeader(http.StatusOK)
		}
	})
	ctx := context.Background()

	list, err := c.List(ctx, "/ip/address")
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(list) != 1 {
		t.Fatalf("want 1 record, got %d", len(list))
	}

	obj, err := c.Add(ctx, "/ip/address", Object{"address": "10.0.0.2/24", "interface": "ether2"})
	if err != nil {
		t.Fatalf("Add: %v", err)
	}
	if obj[".id"] != "*2" {
		t.Fatalf("want .id=*2, got %q", obj[".id"])
	}

	got, err := c.GetByID(ctx, "/ip/address", "*2")
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if got["address"] != "10.0.0.2/24" {
		t.Fatalf("read mismatch: %+v", got)
	}

	upd, err := c.Set(ctx, "/ip/address", "*2", Object{"comment": "updated"})
	if err != nil {
		t.Fatalf("Set: %v", err)
	}
	if upd["comment"] != "updated" {
		t.Fatalf("set mismatch: %+v", upd)
	}

	if err := c.Remove(ctx, "/ip/address", "*2"); err != nil {
		t.Fatalf("Remove: %v", err)
	}
	// Remove on missing record is idempotent (returns nil).
	if err := c.Remove(ctx, "/ip/address", "*2"); err != nil {
		t.Fatalf("Remove(missing): %v", err)
	}
	if _, err := c.GetByID(ctx, "/ip/address", "*2"); !IsNotFound(err) {
		t.Fatalf("want IsNotFound, got %v", err)
	}
}

func TestAPIError(t *testing.T) {
	c := newTestServer(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotAcceptable)
		_ = json.NewEncoder(w).Encode(APIError{Code: 406, Message: "Not Acceptable", Detail: "no such argument"})
	})
	_, err := c.Add(context.Background(), "/ip/address", Object{"bogus": "x"})
	if err == nil {
		t.Fatal("want error")
	}
	if !strings.Contains(err.Error(), "Not Acceptable") || !strings.Contains(err.Error(), "no such argument") {
		t.Fatalf("error format wrong: %v", err)
	}
}

func TestRedirectsAreNotFollowed(t *testing.T) {
	var methods []string
	c := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		methods = append(methods, r.Method)
		http.Redirect(w, r, "/elsewhere", http.StatusMovedPermanently)
	})
	if _, err := c.Add(context.Background(), "/x", Object{"a": "1"}); err == nil {
		t.Fatal("a redirected write was reported as done")
	}
	for _, m := range methods {
		if m == http.MethodGet {
			t.Fatal("the redirect was followed")
		}
	}
}

func TestAServerErrorKeepsItsExplanation(t *testing.T) {
	c := newTestServer(t, func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(`{"error":500,"message":"Internal Server Error","detail":"std failure: timeout"}`))
	})
	c.cfg.MaxRetries, c.cfg.RetryBackoff = 1, time.Millisecond
	_, err := c.List(context.Background(), "/x")
	if err == nil || !strings.Contains(err.Error(), "std failure: timeout") {
		t.Fatalf("err = %v, want the router's explanation", err)
	}
}

func TestARecordWithoutAnIDIsNeverAddressed(t *testing.T) {
	c := newTestServer(t, func(_ http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("%s %s was sent", r.Method, r.URL.Path)
		}
	})
	ctx := context.Background()
	if _, err := c.GetByID(ctx, "/x", ""); err == nil {
		t.Error("GetByID accepted an empty id")
	}
	if _, err := c.Set(ctx, "/x", "", Object{"a": "1"}); err == nil {
		t.Error("Set accepted an empty id")
	}
	if err := c.Remove(ctx, "/x", ""); err == nil {
		t.Error("Remove accepted an empty id")
	}
}

func TestRetriesCanBeTurnedOff(t *testing.T) {
	c, err := New(Config{Host: "https://192.0.2.1", MaxRetries: -1})
	if err != nil {
		t.Fatal(err)
	}
	if c.cfg.MaxRetries != 0 {
		t.Errorf("MaxRetries = %d, want 0", c.cfg.MaxRetries)
	}
}
