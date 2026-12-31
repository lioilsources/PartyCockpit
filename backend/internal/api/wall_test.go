package api

import (
	"bytes"
	"context"
	"encoding/json"
	"image"
	"image/color"
	"image/jpeg"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/lioilsources/PartyCockpit/backend/internal/config"
	"github.com/lioilsources/PartyCockpit/backend/internal/store"
)

type wallCard struct {
	ID, File, Kind, Status, GuestID string
	NSFWScore                       float64
	Meta                            struct {
		Nickname, Theme, Text string
		W, H                  int
	}
}

// newWall is an env whose code and token are those of a fresh wall; the write
// budget is lifted, the caps have their own test.
func newWall(t *testing.T, tweak func(*config.Config)) *env {
	t.Helper()
	e := newEnvWith(t, tweak)
	e.srv.limits = newLimiter(time.Now, 1e6, 1e6)
	var out struct {
		Party        struct{ Code string }
		CockpitToken string
		StageKey     string
	}
	if st := e.admin(map[string]any{"name": "Our wall", "kind": "wall", "themes": []string{" Kindness ", "Courage"}}, &out); st != 201 {
		t.Fatalf("create wall: %d", st)
	}
	e.code, e.token, e.key = out.Party.Code, out.CockpitToken, out.StageKey
	return e
}

// admin posts to /api/parties with the configured admin token.
func (e *env) admin(body, out any) int {
	e.t.Helper()
	b, _ := json.Marshal(body)
	req, _ := http.NewRequest("POST", e.ts.URL+"/api/parties", bytes.NewReader(b))
	req.Header.Set("X-Admin-Token", e.srv.Cfg.AdminToken)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		e.t.Fatal(err)
	}
	defer res.Body.Close()
	if out != nil {
		json.NewDecoder(res.Body).Decode(out)
	}
	return res.StatusCode
}

func (e *env) p(path string) string { return "/api/parties/" + e.code + path }

func (e *env) fetch(path string) (int, http.Header, string) {
	e.t.Helper()
	res, err := http.Get(e.ts.URL + path)
	if err != nil {
		e.t.Fatal(err)
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(res.Body)
	return res.StatusCode, res.Header, string(b)
}

// exifJPEG is a photo with an APP1 (EXIF) segment, as phones make them.
func exifJPEG() []byte {
	img := image.NewRGBA(image.Rect(0, 0, 200, 120))
	for i := range 200 {
		img.Set(i, i%120, color.White)
	}
	var buf bytes.Buffer
	jpeg.Encode(&buf, img, nil)
	b := buf.Bytes()
	app1 := append([]byte{0xFF, 0xE1, 0, 14}, []byte("Exif\x00\x00secret")...)
	return append(append(append([]byte{}, b[:2]...), app1...), b[2:]...)
}

func (e *env) card(gid string, photo []byte, fields map[string]string, out any) int {
	e.t.Helper()
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	if photo != nil {
		fw, _ := mw.CreateFormFile("photo", "card.jpg")
		fw.Write(photo)
	}
	for k, v := range fields {
		mw.WriteField(k, v)
	}
	mw.Close()
	res, err := http.Post(e.ts.URL+e.p("/guests/"+gid+"/cards"), mw.FormDataContentType(), &body)
	if err != nil {
		e.t.Fatal(err)
	}
	defer res.Body.Close()
	if out != nil {
		json.NewDecoder(res.Body).Decode(out)
	}
	return res.StatusCode
}

func (e *env) queue() []wallCard {
	e.t.Helper()
	var q []wallCard
	if st := e.do("GET", e.p("/queue"), nil, &q); st != 200 {
		e.t.Fatalf("queue: %d", st)
	}
	return q
}

func TestCreateWall(t *testing.T) {
	e := newWall(t, func(c *config.Config) { c.WallFooter = "Prototype"; c.PublicURL = "https://wall.test" })
	if len(e.code) != 12 {
		t.Fatalf("code %q, want 12 characters", e.code)
	}
	var p struct {
		Kind, Mode, JoinURL, Footer string
		Themes                      []string
		EndsAt                      int64
	}
	e.do("GET", e.p(""), nil, &p)
	if p.Kind != "wall" || p.Mode != "strict" || strings.Join(p.Themes, "|") != "Kindness|Courage" || p.Footer != "Prototype" {
		t.Fatalf("wall: %+v", p)
	}
	if p.EndsAt < time.Now().AddDate(9, 0, 0).UnixMilli() {
		t.Fatal("a wall must not end soon")
	}
	if p.JoinURL != "https://wall.test/wall/"+e.code+"/add" {
		t.Fatalf("join URL %q", p.JoinURL)
	}
	if _, ok := e.srv.openParty(context.Background()); !ok {
		t.Fatal("the env party is open")
	} else if op, _ := e.srv.openParty(context.Background()); op.Kind != store.KindParty {
		t.Fatal("the box must ignore walls")
	}

	nine := []string{"a", "b", "c", "d", "e", "f", "g", "h", "i"}
	for _, themes := range [][]string{{"Family", "family"}, {"  "}, nine} {
		if st := e.admin(map[string]any{"kind": "wall", "themes": themes}, nil); st != 400 {
			t.Errorf("themes %q: %d, want 400", themes, st)
		}
	}
	if st := e.admin(map[string]any{"kind": "club"}, nil); st != 400 {
		t.Errorf("unknown kind: %d, want 400", st)
	}
	var plain struct {
		Party struct {
			Code, Kind string
			Themes     json.RawMessage
		}
	}
	if st := e.admin(map[string]any{"name": "x"}, &plain); st != 201 || plain.Party.Kind != "party" || len(plain.Party.Code) != 5 || string(plain.Party.Themes) != "[]" {
		t.Fatalf("a party stays a party: %d %+v", st, plain)
	}
}

func TestWallNeedsAdminTokenOnABox(t *testing.T) {
	e := newEnvWith(t, func(c *config.Config) { c.AdminToken = "adm"; c.Box = true })
	if st := e.do("POST", "/api/parties", map[string]any{"kind": "wall"}, nil); st != 401 {
		t.Fatalf("wall without the admin token: %d, want 401", st)
	}
}

func TestCardLifecycle(t *testing.T) {
	e := newWall(t, nil)
	gid := e.guest("") // "Ally"
	if other := e.guest(""); other == gid {
		t.Fatal("two guests, one id")
	}
	photo := exifJPEG()
	if st := e.card(gid, photo, map[string]string{"nickname": "Mary"}, nil); st != 400 {
		t.Fatalf("no consent: %d, want 400", st)
	}
	if st := e.card(gid, nil, map[string]string{"consent": "1"}, nil); st != 400 {
		t.Fatalf("no photo: %d, want 400", st)
	}
	if st := e.card(gid, []byte("not an image"), map[string]string{"consent": "1"}, nil); st != 400 {
		t.Fatalf("not an image: %d, want 400", st)
	}
	if st := e.card(gid, make([]byte, 9<<20), map[string]string{"consent": "1"}, nil); st != 413 {
		t.Fatalf("9 MB: %d, want 413", st)
	}
	viewer := e.dial("role=viewer")
	viewer.waitFor("queue", nil)
	cockpit := e.dial("role=cockpit&token=" + e.token)
	cockpit.waitFor("cockpit", nil)

	var a wallCard
	if st := e.card(gid, photo, map[string]string{"consent": "1", "nickname": " Mary ", "theme": "Elsewhere", "text": "be kind"}, &a); st != 201 {
		t.Fatalf("card: %d", st)
	}
	if a.Kind != "card" || a.Status != "pending" || a.NSFWScore != -1 || a.Meta.Theme != "" || a.Meta.Nickname != "Mary" || a.Meta.Text != "be kind" || a.Meta.W != 200 || a.Meta.H != 120 {
		t.Fatalf("card: %+v", a)
	}
	cockpit.waitFor("cockpit", nil)
	viewer.none("queue", 100*time.Millisecond)

	saved, err := os.ReadFile(filepath.Join(e.srv.partyDir(e.code), a.File))
	if err != nil || bytes.Contains(saved, []byte("Exif")) {
		t.Fatalf("saved photo keeps EXIF (err %v)", err)
	}

	// waiting: the reviewer and the author see it, nobody else
	var st struct {
		Assets              []wallCard
		Guests, Ideas, Jobs json.RawMessage
		Config              map[string]any
	}
	e.do("GET", e.p("/cockpit"), nil, &st)
	key, _ := st.Config["fileKey"].(string)
	if len(st.Config) != 1 || key == "" || len(st.Assets) != 1 || string(st.Guests) != "[]" || string(st.Ideas) != "[]" || string(st.Jobs) != "[]" {
		t.Fatalf("review state: %+v", st)
	}
	pub := "/files/" + e.code + "/" + a.File
	if len(e.queue()) != 0 {
		t.Fatal("a waiting card is in the queue")
	}
	if c, _, _ := e.fetch(pub); c != 404 {
		t.Fatalf("waiting file: %d, want 404", c)
	}
	if c, _, _ := e.fetch(pub + "?k=" + key); c != 200 {
		t.Fatalf("waiting file with the key: %d", c)
	}
	// a CDN keeps a bare 404 of an image; approval makes the very same URL valid
	if _, h, _ := e.fetch(pub); h.Get("Cache-Control") != "no-store" {
		t.Errorf("waiting file: Cache-Control %q", h.Get("Cache-Control"))
	}
	if c, _, _ := e.fetch(e.p("/guests/" + gid + "/files/" + a.File)); c != 200 {
		t.Fatalf("the author's own file: %d", c)
	}

	if c := e.do("POST", e.p("/assets/"+a.ID+"/approve"), nil, nil); c != 204 {
		t.Fatalf("approve: %d", c)
	}
	viewer.waitFor("queue", nil)
	if q := e.queue(); len(q) != 1 || q[0].ID != a.ID || q[0].GuestID == gid {
		t.Fatalf("queue: %+v", q)
	}
	if c, _, _ := e.fetch(pub); c != 200 {
		t.Fatalf("approved file: %d", c)
	}

	theme := e.p("/assets/" + a.ID + "/theme")
	if c := e.do("PUT", theme, map[string]any{"theme": "Courage"}, nil); c != 204 {
		t.Fatalf("theme: %d", c)
	}
	viewer.waitFor("queue", nil)
	if q := e.queue(); q[0].Meta.Theme != "Courage" || q[0].Meta.Text != "be kind" {
		t.Fatalf("theme not saved: %+v", q[0])
	}
	if c := e.do("PUT", theme, map[string]any{"theme": "Elsewhere"}, nil); c != 400 {
		t.Fatalf("unknown theme: %d, want 400", c)
	}
	if c := e.do("PUT", e.p("/assets/nope/theme"), map[string]any{"theme": ""}, nil); c != 404 {
		t.Fatalf("theme of nothing: %d, want 404", c)
	}

	if c := e.do("DELETE", e.p("/queue/"+a.ID), nil, nil); c != 204 || len(e.queue()) != 0 {
		t.Fatalf("remove from the wall: %d", c)
	}
	if c, _, _ := e.fetch(pub); c != 404 {
		t.Fatalf("removed file: %d, want 404", c)
	}
}

func TestCardCaps(t *testing.T) {
	e := newWall(t, nil)
	gid := e.guest("Mary")
	clock := time.Now()
	e.srv.Store.Now = func() time.Time { return clock }
	ok := map[string]string{"consent": "1"}
	for i := range maxCardsPerGuest {
		if st := e.card(gid, exifJPEG(), ok, nil); st != 201 {
			t.Fatalf("card %d: %d", i+1, st)
		}
		if i == maxCardsPerMinute-1 {
			if st := e.card(gid, exifJPEG(), ok, nil); st != 429 {
				t.Fatalf("third card in a minute: %d, want 429", st)
			}
		}
		if i%maxCardsPerMinute == maxCardsPerMinute-1 {
			clock = clock.Add(2 * time.Minute)
		}
	}
	if st := e.card(gid, exifJPEG(), ok, nil); st != 409 {
		t.Fatalf("sixth card: %d, want 409", st)
	}
}

func TestWallAndPartyAreApart(t *testing.T) {
	e := newWall(t, nil)
	gid := e.guest("Mary")
	for _, r := range [][2]string{
		{"POST", "/guests/" + gid + "/stickers"}, {"POST", "/guests/" + gid + "/photos"}, {"POST", "/guests/" + gid + "/music/search"},
		{"POST", "/guests/" + gid + "/reactions"}, {"POST", "/lottery"}, {"POST", "/scene"}, {"POST", "/panic"}, {"POST", "/pair"},
		{"GET", "/recap"}, {"GET", "/recap.zip"}, {"GET", "/music"}, {"GET", "/preflight"}, {"PUT", "/queue"},
	} {
		if st := e.do(r[0], e.p(r[1]), map[string]any{"kind": "slideshow"}, nil); st != 404 {
			t.Errorf("%s %s on a wall: %d, want 404", r[0], r[1], st)
		}
	}
	for _, body := range []map[string]any{{"mode": "relaxed"}, {"autoLive": true}, {"djfyCode": "ABC"}, {"endsAt": time.Now().Add(time.Hour).UnixMilli()}, {"loopMode": "loop"}, {"themes": []string{"a", "A"}}} {
		if st := e.do("PATCH", e.p(""), body, nil); st != 400 {
			t.Errorf("PATCH %v on a wall: %d, want 400", body, st)
		}
	}
	var p struct {
		Name   string
		Themes []string
	}
	if st := e.do("PATCH", e.p(""), map[string]any{"name": "New", "themes": []string{"Family"}}, nil); st != 204 {
		t.Fatalf("PATCH: %d", st)
	}
	if e.do("GET", e.p(""), nil, &p); p.Name != "New" || len(p.Themes) != 1 || p.Themes[0] != "Family" {
		t.Fatalf("patched wall: %+v", p)
	}
	for _, q := range []string{"role=stage&key=" + e.key, "role=guest", "role=streamer&key=x"} {
		if st := e.dialStatus(q); st != 400 {
			t.Errorf("socket %s on a wall: %d, want 400", q, st)
		}
	}
	for range maxGuestSocketsPerIP {
		e.dial("role=viewer").waitFor("party", nil)
	}
	if st := e.dialStatus("role=viewer"); st != 429 {
		t.Errorf("viewer over the per-IP cap: %d, want 429", st)
	}

	// and the other way round
	party := newEnv(t)
	pg := party.guest("Ema")
	if st := party.card(pg, exifJPEG(), map[string]string{"consent": "1"}, nil); st != 404 {
		t.Errorf("card on a party: %d, want 404", st)
	}
	if st := party.do("PUT", party.p("/assets/x/theme"), map[string]any{"theme": ""}, nil); st != 404 {
		t.Errorf("theme on a party: %d, want 404", st)
	}
	if st := party.dialStatus("role=viewer"); st != 400 {
		t.Errorf("viewer on a party: %d, want 400", st)
	}
}

// wallWeb serves the real wall.html, so the test guards what is in it.
func wallWeb(t *testing.T) fstest.MapFS {
	t.Helper()
	html, err := os.ReadFile("../../../frontend/wall.html")
	if err != nil {
		t.Fatal(err)
	}
	return fstest.MapFS{
		"index.html": {Data: []byte("PartyCockpit")}, "wall.html": {Data: html}, "wall-icon.svg": {Data: []byte("<svg/>")},
		"manifest.webmanifest": {Data: []byte("{}")}, "icon.svg": {Data: []byte("<svg/>")}, "assets/a.js": {Data: []byte("js")},
	}
}

func TestWallPageHasNothingOfTheParty(t *testing.T) {
	e := newWall(t, nil)
	e.srv.Web = wallWeb(t)
	for _, path := range []string{"", "/add", "/review", "/screen"} {
		st, _, body := e.fetch("/wall/" + e.code + path)
		if st != 200 || !strings.Contains(body, `lang="en"`) {
			t.Fatalf("/wall%s: %d", path, st)
		}
		for _, bad := range []string{"PartyCockpit", "Party", "manifest", "apple-touch-icon"} {
			if strings.Contains(body, bad) {
				t.Errorf("/wall%s contains %q", path, bad)
			}
		}
	}
}

func TestWallOnly(t *testing.T) {
	e := newWall(t, func(c *config.Config) { c.WallOnly, c.AdminToken = true, "adm" })
	e.srv.Web = wallWeb(t)
	for _, path := range []string{"/", "/index.html", "/join/X", "/stage/X", "/cockpit/X", "/recap/X", "/react/cockpit/X", "/manifest.webmanifest", "/icon.svg",
		"/icon-512.png", "/apple-touch-icon.png", "/api/styles", "/api/motions", "/api/gallery", "/api/glyphs", "/api/webtoon", "/stylemaps/x", "/glyphs/a/b",
		"/webtoon/a/b", "/metrics", "/box", "/api/box", "/assets/", "/assets/missing.js", "/api/parties/" + e.code + "/unknown"} {
		st, _, body := e.fetch(path)
		if st != 404 || strings.Contains(body, "PartyCockpit") {
			t.Errorf("%s: %d %q, want 404", path, st, body)
		}
	}
	for _, path := range []string{"/wall/" + e.code, "/wall-icon.svg", "/assets/a.js", "/healthz", e.p("")} {
		if st, _, _ := e.fetch(path); st != 200 {
			t.Errorf("%s: %d, want 200", path, st)
		}
	}
	st, h, body := e.fetch("/robots.txt")
	if st != 200 || !strings.Contains(body, "Disallow: /") {
		t.Errorf("robots.txt: %d %q", st, body)
	}
	if h.Get("X-Robots-Tag") != "noindex, nofollow" || h.Get("Content-Security-Policy") == "" || h.Get("Content-Security-Policy-Report-Only") != "" {
		t.Errorf("headers: %v", h)
	}
	if st := e.admin(map[string]any{"kind": "party"}, nil); st != 400 {
		t.Errorf("a party on a wall instance: %d, want 400", st)
	}
	if st := e.do("POST", "/api/parties", map[string]any{"kind": "wall"}, nil); st != 401 {
		t.Errorf("wall without the admin token: %d, want 401", st)
	}
}

func TestWallClientIPBehindCloudflare(t *testing.T) {
	r, _ := http.NewRequest("GET", "/", nil)
	r.RemoteAddr = "127.0.0.1:1"
	r.Header.Set("X-Forwarded-For", "made-up, real")
	r.Header.Set("CF-Connecting-IP", "real")
	s := &Server{Cfg: config.Config{WallOnly: true, TrustProxy: true}}
	if ip := s.clientIP(r); ip != "real" {
		t.Errorf("behind Cloudflare: %q", ip)
	}
	s.Cfg.TrustProxy = false
	if ip := s.clientIP(r); ip != "127.0.0.1" {
		t.Errorf("without a trusted proxy: %q", ip)
	}
}

func TestSmallCard(t *testing.T) {
	e := newWall(t, nil)
	gid := e.guest("Mary")
	var photo bytes.Buffer
	jpeg.Encode(&photo, image.NewGray(image.Rect(0, 0, 1200, 900)), nil)
	var a wallCard
	if c := e.card(gid, photo.Bytes(), map[string]string{"consent": "1"}, &a); c != 201 {
		t.Fatalf("card: %d", c)
	}
	small := "/files/" + e.code + "/" + a.File + "?size=small"
	if c, _, _ := e.fetch(small); c != 404 {
		t.Fatalf("small copy of a waiting card: %d, want 404", c)
	}
	e.do("POST", e.p("/assets/"+a.ID+"/approve"), nil, nil)
	for range 2 { // made, then kept
		c, h, body := e.fetch(small)
		cfg, _, err := image.DecodeConfig(strings.NewReader(body))
		if c != 200 || h.Get("Content-Type") != "image/jpeg" || err != nil || cfg.Width != 640 || cfg.Height != 480 {
			t.Fatalf("small copy: %d %q %dx%d %v", c, h.Get("Content-Type"), cfg.Width, cfg.Height, err)
		}
	}
	if c, _, _ := e.fetch("/files/" + e.code + "/" + a.File + ".small"); c != 404 {
		t.Errorf("small copy by its own name: %d, want 404", c)
	}
	e.do("DELETE", e.p("/queue/"+a.ID), nil, nil)
	if c, _, _ := e.fetch(small); c != 404 {
		t.Errorf("small copy after removal: %d, want 404", c)
	}
	real := e.srv.Store.Now
	e.srv.Store.Now = func() time.Time { return real().Add(8 * 24 * time.Hour) }
	e.srv.purgeRejectedCards(context.Background())
	if left, _ := filepath.Glob(filepath.Join(e.srv.partyDir(e.code), "*")); len(left) != 0 {
		t.Errorf("files left after the purge: %v", left)
	}
}

func TestJanitorPurgesRejectedCards(t *testing.T) {
	e := newWall(t, nil)
	gid := e.guest("Mary")
	var gone, kept wallCard
	e.card(gid, exifJPEG(), map[string]string{"consent": "1"}, &gone)
	e.card(gid, exifJPEG(), map[string]string{"consent": "1"}, &kept)
	e.do("POST", e.p("/assets/"+gone.ID+"/reject"), nil, nil)
	ctx := context.Background()
	exists := func(c wallCard) bool {
		_, err := os.Stat(filepath.Join(e.srv.partyDir(e.code), c.File))
		return err == nil
	}
	e.srv.purgeRejectedCards(ctx)
	if !exists(gone) {
		t.Fatal("a fresh rejected card must stay restorable")
	}
	real := e.srv.Store.Now
	e.srv.Store.Now = func() time.Time { return real().Add(8 * 24 * time.Hour) }
	e.srv.purgeRejectedCards(ctx)
	if exists(gone) || !exists(kept) {
		t.Fatalf("after 8 days: rejected file there %v, waiting file there %v", exists(gone), exists(kept))
	}
	if cards, _ := e.srv.Store.WallCards(ctx, e.code); len(cards) != 1 || cards[0].ID != kept.ID {
		t.Fatalf("cards left: %+v", cards)
	}
}

func TestWallConfig(t *testing.T) {
	t.Setenv("PC_WALL_ONLY", "1")
	t.Setenv("PC_ADMIN_TOKEN", "")
	t.Setenv("PC_BOX", "1")
	t.Setenv("PC_WALL_FOOTER", strings.Repeat("é", 200))
	c := config.Load()
	if c.Validate() == nil {
		t.Error("PC_WALL_ONLY without PC_ADMIN_TOKEN must not start")
	}
	if c.Box || len([]rune(c.WallFooter)) != 160 {
		t.Errorf("box %v, footer %d runes", c.Box, len([]rune(c.WallFooter)))
	}
	t.Setenv("PC_ADMIN_TOKEN", "x")
	if err := config.Load().Validate(); err != nil {
		t.Error(err)
	}
}
