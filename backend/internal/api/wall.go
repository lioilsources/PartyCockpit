package api

// Walls (D23): people write a declaration by hand, photograph the card and
// send it from a phone; it shows on the wall once the reviewer approves it.
// Kept apart from the party code so it can move to its own repo.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/lioilsources/PartyCockpit/backend/internal/hub"
	"github.com/lioilsources/PartyCockpit/backend/internal/providers"
	"github.com/lioilsources/PartyCockpit/backend/internal/store"
)

const (
	maxWallGuests      = 5000
	maxThemes          = 8
	maxCardsPerGuest   = 5
	maxCardsPerMinute  = 2
	maxCardBytes       = 8 << 20
	smallCardSide      = 640 // two columns on a phone, a fifth of a desktop, both on a sharp display
	rejectedCardMaxAge = 7 * 24 * time.Hour
)

// wallRoutes is everything a wall answers; any other party route is a 404 for it.
var wallRoutes = map[string]bool{
	"GET /api/parties/{code}":                           true,
	"POST /api/parties/{code}/guests":                   true,
	"GET /api/parties/{code}/guests/{gid}/assets":       true,
	"GET /api/parties/{code}/guests/{gid}/files/{name}": true,
	"POST /api/parties/{code}/guests/{gid}/cards":       true,
	"GET /api/parties/{code}/queue":                     true,
	"GET /api/parties/{code}/cockpit":                   true,
	"POST /api/parties/{code}/cockpit/ticket":           true,
	"POST /api/parties/{code}/cockpit/rotate":           true,
	"PATCH /api/parties/{code}":                         true,
	"POST /api/parties/{code}/assets/{id}/approve":      true,
	"POST /api/parties/{code}/assets/{id}/reject":       true,
	"PUT /api/parties/{code}/assets/{id}/theme":         true,
	"DELETE /api/parties/{code}/queue/{id}":             true,
}

// wallOnlyRoutes make no sense for a party.
var wallOnlyRoutes = map[string]bool{
	"POST /api/parties/{code}/guests/{gid}/cards": true,
	"PUT /api/parties/{code}/assets/{id}/theme":   true,
}

// kindAllows reports whether a party of this kind answers the route.
func (s *Server) kindAllows(p store.Party, pattern string) bool {
	if p.Kind == store.KindWall {
		return wallRoutes[pattern]
	}
	return !s.Cfg.WallOnly && !wallOnlyRoutes[pattern]
}

// kindRole reports whether the socket role exists for this kind of party.
func kindRole(p store.Party, role hub.Role) bool {
	if p.Kind == store.KindWall {
		return role == hub.Viewer || role == hub.Cockpit
	}
	return role != hub.Viewer
}

// ── wall ───────────────────────────────────────────────────────────────────

func cleanThemes(in []string) ([]string, error) {
	if len(in) > maxThemes {
		return nil, fmt.Errorf("at most %d themes", maxThemes)
	}
	out, seen := []string{}, map[string]bool{}
	for _, t := range in {
		t = clean(t, 24)
		if t == "" {
			return nil, errors.New("a theme is empty")
		}
		if k := strings.ToLower(t); seen[k] {
			return nil, fmt.Errorf("theme %q is there twice", t)
		} else {
			seen[k] = true
		}
		out = append(out, t)
	}
	return out, nil
}

func (s *Server) createWall(w http.ResponseWriter, r *http.Request, name string, themes []string) {
	// a box lets the first party in without the token; that is not meant for walls
	if s.Cfg.AdminToken != "" && !eq(r.Header.Get("X-Admin-Token"), s.Cfg.AdminToken) {
		writeErr(w, 401, "neplatný admin token")
		return
	}
	if name == "" {
		name = "Wall"
	}
	themes, err := cleanThemes(themes)
	if err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	p, err := s.Store.CreateWall(r.Context(), name, themes)
	if err != nil {
		serverErr(w, r, err)
		return
	}
	s.writeCreated(w, r, p)
}

// patchWall: a wall only has a name and themes to change; it is always strict.
func (s *Server) patchWall(w http.ResponseWriter, r *http.Request, p store.Party, in store.PartyPatch) {
	if in.Mode != nil || in.LoopMode != nil || in.DJfyCode != nil || in.AutoLive != nil || in.EndsAt != nil {
		writeErr(w, 400, "a wall takes only name and themes")
		return
	}
	if in.Name != nil {
		n := clean(*in.Name, 60)
		if n == "" {
			writeErr(w, 400, "name is empty")
			return
		}
		in.Name = &n
	}
	if in.Themes != nil {
		t, err := cleanThemes(*in.Themes)
		if err != nil {
			writeErr(w, 400, err.Error())
			return
		}
		in.Themes = &t
	}
	if err := s.Store.UpdateParty(r.Context(), p.Code, in); err != nil {
		serverErr(w, r, err)
		return
	}
	s.broadcastParty(r, p.Code)
	w.WriteHeader(204)
}

// wallPayload is the reviewer's state: every card, and the key to show pending ones.
func (s *Server) wallPayload(ctx context.Context, p store.Party) (cockpitState, error) {
	cards, err := s.Store.WallCards(ctx, p.Code)
	return cockpitState{
		Assets: orEmpty(cards), Guests: []store.Guest{}, Ideas: []store.Idea{}, Jobs: []store.JobStats{},
		Clients: s.Hub.Counts(p.Code), Config: map[string]any{"fileKey": fileKey(p)},
	}, err
}

// ── cards ──────────────────────────────────────────────────────────────────

// createCard stores the photo of a handwritten card as it is (only scaled and
// re-encoded, which drops EXIF) and leaves it waiting for the reviewer.
func (s *Server) createCard(w http.ResponseWriter, r *http.Request, p store.Party, g store.Guest) {
	if !s.allowIP(w, r, 5) {
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxCardBytes)
	if err := r.ParseMultipartForm(maxCardBytes); err != nil {
		if tooBig := (*http.MaxBytesError)(nil); errors.As(err, &tooBig) {
			writeErr(w, 413, "fotka je moc velká")
			return
		}
		writeErr(w, 400, "chybí fotka")
		return
	}
	if r.FormValue("consent") != "1" {
		writeErr(w, 400, "chybí souhlas")
		return
	}
	f, _, err := r.FormFile("photo")
	if err != nil {
		writeErr(w, 400, "chybí fotka")
		return
	}
	raw, err := io.ReadAll(f)
	f.Close()
	if err != nil {
		writeErr(w, 400, "chyba při čtení fotky")
		return
	}

	s.cardMu.Lock()
	defer s.cardMu.Unlock()
	ctx := r.Context()
	total, err := s.Store.GuestPosts(ctx, p.Code, g.ID, "card", 0)
	if err != nil {
		serverErr(w, r, err)
		return
	}
	if total >= maxCardsPerGuest {
		writeErr(w, 409, "víc kartiček už přidat nejde")
		return
	}
	recent, err := s.Store.GuestPosts(ctx, p.Code, g.ID, "card", s.Store.Now().Add(-time.Minute).UnixMilli())
	if err != nil {
		serverErr(w, r, err)
		return
	}
	if recent >= maxCardsPerMinute {
		writeErr(w, 429, "moc rychle, chvilku počkej")
		return
	}
	photo, width, height, err := providers.Normalise(raw)
	if err != nil {
		writeErr(w, 400, "fotku se nepodařilo načíst")
		return
	}

	theme := r.FormValue("theme")
	if !slices.Contains(p.Themes, theme) {
		theme = ""
	}
	meta, _ := json.Marshal(map[string]any{
		"nickname": clean(r.FormValue("nickname"), 40), "theme": theme, "text": clean(r.FormValue("text"), 400),
		"w": width, "h": height,
	})
	id := store.NewID(10)
	path := filepath.Join(s.partyDir(p.Code), id+".jpg")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		serverErr(w, r, err)
		return
	}
	if err := os.WriteFile(path, photo, 0o644); err != nil {
		os.Remove(path)
		serverErr(w, r, err)
		return
	}
	a, err := s.Store.CreateAsset(ctx, store.Asset{ID: id, PartyCode: p.Code, GuestID: g.ID, Kind: "card",
		File: id + ".jpg", Meta: meta, NSFWScore: -1, Status: "pending"})
	if err != nil {
		os.Remove(path)
		serverErr(w, r, err)
		return
	}
	s.pushCockpit(ctx, p)
	writeJSON(w, 201, a)
}

func (s *Server) setCardTheme(w http.ResponseWriter, r *http.Request, p store.Party) {
	var in struct {
		Theme string `json:"theme"`
	}
	if err := readJSON(r, &in); err != nil || (in.Theme != "" && !slices.Contains(p.Themes, in.Theme)) {
		writeErr(w, 400, "unknown theme")
		return
	}
	ctx := r.Context()
	if err := s.Store.SetCardTheme(ctx, p.Code, r.PathValue("id"), in.Theme); errors.Is(err, store.ErrNotFound) {
		writeErr(w, 404, "asset nenalezen")
		return
	} else if err != nil {
		serverErr(w, r, err)
		return
	}
	s.pushQueue(ctx, p.Code)
	s.pushCockpit(ctx, p)
	w.WriteHeader(204)
}

// smallCardPath is where the smaller copy of a card for the grid is kept. It is no asset
// of its own, so /files never serves it by name.
func smallCardPath(path string) string { return path + ".small" }

// smallCard returns the path of the smaller copy, made on the first request. The wall
// shows dozens of cards at once; full photos (0.5 MB each) take seconds on a home uplink.
// Any trouble falls back to the full photo.
func (s *Server) smallCard(path string) string {
	small := smallCardPath(path)
	if _, err := os.Stat(small); err == nil {
		return small
	}
	s.cardMu.Lock()
	defer s.cardMu.Unlock()
	if _, err := os.Stat(small); err == nil {
		return small
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return path
	}
	out, err := providers.Shrink(raw, smallCardSide)
	if err == nil {
		// readers must never see half a file
		if err = os.WriteFile(small+".tmp", out, 0o644); err == nil {
			err = os.Rename(small+".tmp", small)
		}
	}
	if err != nil {
		slog.Error("small card", "err", err)
		return path
	}
	return small
}

// purgeRejectedCards (janitor): a refused photo is not kept.
func (s *Server) purgeRejectedCards(ctx context.Context) {
	cards, err := s.Store.DeleteRejectedCards(ctx, rejectedCardMaxAge)
	if err != nil {
		slog.Error("janitor cards", "err", err)
		return
	}
	walls := map[string]bool{}
	for _, a := range cards {
		if err := os.Remove(filepath.Join(s.partyDir(a.PartyCode), a.File)); err != nil && !errors.Is(err, fs.ErrNotExist) {
			slog.Error("janitor card file", "asset", a.ID, "err", err)
		}
		os.Remove(smallCardPath(filepath.Join(s.partyDir(a.PartyCode), a.File)))
		walls[a.PartyCode] = true
	}
	for code := range walls {
		if p, err := s.Store.Party(ctx, code); err == nil {
			s.pushCockpit(ctx, p)
		}
	}
	if len(cards) > 0 {
		slog.Info("janitor purged rejected cards", "n", len(cards))
	}
}

// ── pages ──────────────────────────────────────────────────────────────────

// wallPage: the wall pages are their own HTML and bundle, nothing of the party app.
func (s *Server) wallPage(w http.ResponseWriter, r *http.Request) {
	if _, err := fs.Stat(s.Web, "wall.html"); err != nil {
		http.Error(w, "Not found", http.StatusNotFound)
		return
	}
	w.Header().Set("Cache-Control", "no-cache")
	http.ServeFileFS(w, r, s.Web, "wall.html")
}

// wallGate (PC_WALL_ONLY=1) lets through only what a wall needs; the party
// pages, catalogs and metrics do not exist on a public instance.
func wallGate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path
		if path == "/robots.txt" {
			w.Header().Set("Content-Type", "text/plain; charset=utf-8")
			io.WriteString(w, "User-agent: *\nDisallow: /\n")
			return
		}
		if path == "/healthz" || path == "/api/parties" || path == "/wall-icon.svg" {
			next.ServeHTTP(w, r)
			return
		}
		for _, prefix := range []string{"/wall/", "/api/parties/", "/files/", "/ws/parties/", "/assets/"} {
			if strings.HasPrefix(path, prefix) {
				next.ServeHTTP(w, r)
				return
			}
		}
		http.Error(w, "Not found", http.StatusNotFound)
	})
}

// wallHeaders: the public instance enforces the CSP and stays out of search engines.
func wallHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Del("Content-Security-Policy-Report-Only")
		h.Set("Content-Security-Policy", csp)
		h.Set("X-Robots-Tag", "noindex, nofollow")
		next.ServeHTTP(w, r)
	})
}
