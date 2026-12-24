package provider

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

// fakeRouter is an in-memory RouterOS REST endpoint: enough of print, add, set,
// unset, move and remove to run a resource through its whole life.
type fakeRouter struct {
	mu       sync.Mutex
	url      string
	rows     map[string][]map[string]string
	settings map[string]map[string]string
	unset    map[string][]string
	lastMenu string
	nextID   int
	version  string
	board    string
	writes   int
}

func newFakeRouter(t *testing.T) *fakeRouter {
	t.Helper()
	f := &fakeRouter{
		rows:     map[string][]map[string]string{},
		settings: map[string]map[string]string{},
		unset:    map[string][]string{},
	}
	srv := httptest.NewServer(http.HandlerFunc(f.serve))
	t.Cleanup(srv.Close)
	f.url = srv.URL
	return f
}

func (f *fakeRouter) serve(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	path := strings.TrimPrefix(r.URL.Path, "/rest")
	body := map[string]string{}
	if r.ContentLength > 0 {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			reply(w, http.StatusBadRequest, map[string]any{"error": 400, "message": err.Error()})
			return
		}
	}
	for k, v := range body {
		body[k] = deviceSpelling(v)
	}
	switch path {
	case "/system/resource":
		reply(w, http.StatusOK, map[string]string{"board-name": firstNonEmpty(f.board, "Fake"), "version": firstNonEmpty(f.version, "7.24.1")})
		return
	case "/console/inspect":
		f.inspect(w, body)
		return
	}
	if r.Method != http.MethodGet {
		f.writes++
	}
	menu, id := path, ""
	if i := strings.LastIndex(path, "/*"); i >= 0 {
		menu, id = path[:i], path[i+1:]
	}
	switch r.Method {
	case http.MethodGet:
		f.print(w, menu, id)
	case http.MethodPut:
		f.nextID++
		body[".id"] = fmt.Sprintf("*%X", f.nextID)
		f.rows[menu] = append(f.rows[menu], body)
		reply(w, http.StatusCreated, body)
	case http.MethodPatch:
		row := f.find(menu, id)
		if row == nil {
			notFound(w)
			return
		}
		for k, v := range body {
			row[k] = v
		}
		reply(w, http.StatusOK, row)
	case http.MethodDelete:
		if f.find(menu, id) == nil {
			notFound(w)
			return
		}
		f.remove(menu, id)
		w.WriteHeader(http.StatusNoContent)
	case http.MethodPost:
		f.command(w, path, body)
	}
}

func (f *fakeRouter) print(w http.ResponseWriter, menu, id string) {
	f.lastMenu = menu
	if id != "" {
		row := f.find(menu, id)
		if row == nil {
			notFound(w)
			return
		}
		reply(w, http.StatusOK, row)
		return
	}
	if s, ok := f.settings[menu]; ok {
		reply(w, http.StatusOK, s)
		return
	}
	rows := f.rows[menu]
	if rows == nil {
		rows = []map[string]string{}
	}
	reply(w, http.StatusOK, rows)
}

func (f *fakeRouter) command(w http.ResponseWriter, path string, body map[string]string) {
	i := strings.LastIndex(path, "/")
	menu, verb := path[:i], path[i+1:]
	switch verb {
	case "set":
		if f.settings[menu] == nil {
			f.settings[menu] = map[string]string{}
		}
		for k, v := range body {
			f.settings[menu][k] = v
		}
	case "unset":
		if row := f.find(menu, firstNonEmpty(body["numbers"], body[".id"])); row != nil {
			delete(row, body["value-name"])
		}
	case "move":
		row := f.find(menu, body["numbers"])
		f.remove(menu, body["numbers"])
		at := len(f.rows[menu])
		for i, r := range f.rows[menu] {
			if r[".id"] == body["destination"] {
				at = i
			}
		}
		rest := append([]map[string]string{row}, f.rows[menu][at:]...)
		f.rows[menu] = append(f.rows[menu][:at:at], rest...)
	}
	reply(w, http.StatusOK, []any{})
}

func (f *fakeRouter) inspect(w http.ResponseWriter, body map[string]string) {
	out := []map[string]string{}
	for menu, props := range f.unset {
		if body["request"] == "completion" && strings.HasPrefix(body["input"], menu+"/unset ") {
			for _, p := range props {
				out = append(out, map[string]string{"completion": p})
			}
		}
	}
	reply(w, http.StatusOK, out)
}

func (f *fakeRouter) find(menu, id string) map[string]string {
	for _, r := range f.rows[menu] {
		if r[".id"] == id {
			return r
		}
	}
	return nil
}

func (f *fakeRouter) remove(menu, id string) {
	kept := []map[string]string{}
	for _, r := range f.rows[menu] {
		if r[".id"] != id {
			kept = append(kept, r)
		}
	}
	f.rows[menu] = kept
}

// edit changes the only record of menu, whether it is a row or a settings menu.
func (f *fakeRouter) edit(menu, id string, change func(map[string]string)) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if s, ok := f.settings[menu]; ok {
		change(s)
		return
	}
	if row := f.find(menu, id); row != nil {
		change(row)
	}
}

func deviceSpelling(v string) string {
	switch v {
	case "yes":
		return "true"
	case "no":
		return "false"
	}
	return v
}

func notFound(w http.ResponseWriter) {
	reply(w, http.StatusNotFound, map[string]any{"error": 404, "message": "Not Found", "detail": "no such item"})
}

func reply(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}
