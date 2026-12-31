// Package config reads the whole runtime configuration from the environment.
// Nothing secret has a default: the repo is public (DECISIONS.md D8).
package config

import (
	"encoding/json"
	"errors"
	"log/slog"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Addr      string // PC_ADDR, default ":8098" (8097 is taken by djfy-relay)
	PublicURL string // PC_PUBLIC_URL, LAN URL printed into the QR; empty = from the request Host
	DataDir   string // PC_DATA_DIR
	// AdminToken guards POST /api/parties. Empty = anyone on the LAN may create a party.
	AdminToken string
	// TrustProxy: take the client IP from X-Forwarded-For (PC_TRUST_PROXY=1),
	// only when a reverse proxy sits in front; rate limits key on it.
	TrustProxy bool
	PartyTTL   time.Duration // PC_PARTY_TTL, how long a party lives; files are purged 7 days after
	Workers    int           // PC_WORKERS, concurrent GPU jobs

	// Optional HTTPS listener. Phones need a secure origin for the camera
	// (browser streaming); everything else works over plain LAN http.
	TLSAddr string // PC_TLS_ADDR, default ":8443"
	TLSCert string // PC_TLS_CERT, PEM file; empty = no HTTPS
	TLSKey  string // PC_TLS_KEY
	// ICEServers is the RTCPeerConnection iceServers JSON (PC_ICE_SERVERS); default [].
	ICEServers json.RawMessage

	// FineTuneGallery (slideshow source).
	GalleryURL               string // FINETUNE_URL
	GalleryAllowUnclassified bool   // FINETUNE_ALLOW_UNCLASSIFIED: show images without a taxonomy band

	// DJfy relay (now playing + shared queue).
	DJfyURL string // DJFY_URL

	// Restyle provider: "restyler" (Restyler backend, restyle_flux), "comfy" (the same
	// restyle_flux graph straight on COMFY_URL), "kontext" (AiStack flux-kontext NIM)
	// or "mock" (local colour filter, no GPU).
	RestyleProvider string // RESTYLE_PROVIDER
	RestylerURL     string // RESTYLER_API_URL
	RestylerToken   string // RESTYLER_APP_TOKEN
	RestylerUser    string // RESTYLER_USER
	AiStackURL      string // AISTACK_URL
	AiStackProject  string // AISTACK_PROJECT
	CFClientID      string // CF_ACCESS_CLIENT_ID (shared by Restyler and AiStack hosts)
	CFClientSecret  string // CF_ACCESS_CLIENT_SECRET

	// Animation provider (M4): "comfy" (ComfyUI host, e.g. the L40S via tunnel),
	// "restyler" (Restyler live_portrait; no dances) or "mock" (animated GIF).
	AnimateProvider string // ANIMATE_PROVIDER
	ComfyURL        string // COMFY_URL
	ComfyToken      string // COMFY_TOKEN, sent as Bearer (a token-checking proxy in front of ComfyUI)
	DriverDir       string // PC_DRIVER_DIR, LivePortrait driver clips <motion>.mp4 to upload
	AnimWorkers     int    // PC_ANIM_WORKERS

	// Live subtitles (M7): the Translator server (../Translator). Empty = only
	// typed subtitles from the Cockpit.
	TranslatorURL   string // TRANSLATOR_URL
	TranslatorToken string // TRANSLATOR_TOKEN

	// Party box (D20): a Raspberry Pi or mini PC with the stage on its own HDMI.
	Box          bool    // PC_BOX=1
	BoxAutoParty bool    // PC_BOX_AUTOPARTY=1: create a party at boot when none is open
	BoxName      string  // PC_BOX_NAME
	BoxAudio     bool    // PC_BOX_AUDIO=1: the stage listens to a microphone (?audio=1)
	MaxLive      int     // PC_MAX_LIVE: live streams on the wall (9; a Pi 5 decodes 4)
	StageScale   float64 // PC_STAGE_SCALE: default shader resolution (0.6; Pi 0.5)

	// CockpitUI picks the operator UI behind /cockpit/<code> (D21): "svelte" or
	// "react". Both are embedded; /react/cockpit/<code> always serves React.
	CockpitUI string // PC_COCKPIT_UI

	// GlyphsDir is HandWrittenStickers' assets/glyphs (sheets.json + one dir per
	// sheet). Empty = sticker notes in the Caveat font (D16).
	GlyphsDir string // PC_GLYPHS_DIR

	// Public wall instance (D23): only the wall pages and their API exist.
	WallOnly   bool   // PC_WALL_ONLY=1, needs PC_ADMIN_TOKEN
	WallFooter string // PC_WALL_FOOTER, plain text under every wall, at most 160 characters

	// Moderation classifier: "none" (everything waits for the operator) or "aistack" (WD14 tagger).
	Moderation     string  // MODERATION
	AutoApproveMax float64 // SFW_AUTO_APPROVE_MAX, NSFW score at or below which relaxed mode auto-approves
}

func Load() Config {
	c := Config{
		Addr:                     env("PC_ADDR", ":8098"),
		PublicURL:                strings.TrimRight(env("PC_PUBLIC_URL", ""), "/"),
		DataDir:                  env("PC_DATA_DIR", "./data"),
		AdminToken:               env("PC_ADMIN_TOKEN", ""),
		TrustProxy:               env("PC_TRUST_PROXY", "") == "1",
		PartyTTL:                 dur("PC_PARTY_TTL", 24*time.Hour),
		Workers:                  num("PC_WORKERS", 2),
		TLSAddr:                  env("PC_TLS_ADDR", ":8443"),
		TLSCert:                  env("PC_TLS_CERT", ""),
		TLSKey:                   env("PC_TLS_KEY", ""),
		ICEServers:               iceServers(env("PC_ICE_SERVERS", "[]")),
		GalleryURL:               strings.TrimRight(env("FINETUNE_URL", "https://finetune.ol1n.com"), "/"),
		GalleryAllowUnclassified: env("FINETUNE_ALLOW_UNCLASSIFIED", "") == "1",
		DJfyURL:                  strings.TrimRight(env("DJFY_URL", "https://djfy.ol1n.com"), "/"),
		RestyleProvider:          env("RESTYLE_PROVIDER", "mock"),
		RestylerURL:              strings.TrimRight(env("RESTYLER_API_URL", "https://restyler-api.ol1n.com"), "/"),
		RestylerToken:            env("RESTYLER_APP_TOKEN", ""),
		RestylerUser:             env("RESTYLER_USER", "partycockpit"),
		AiStackURL:               strings.TrimRight(env("AISTACK_URL", "https://llm.ol1n.com"), "/"),
		AiStackProject:           env("AISTACK_PROJECT", "partycockpit"),
		CFClientID:               env("CF_ACCESS_CLIENT_ID", ""),
		CFClientSecret:           env("CF_ACCESS_CLIENT_SECRET", ""),
		AnimateProvider:          env("ANIMATE_PROVIDER", "mock"),
		ComfyURL:                 strings.TrimRight(env("COMFY_URL", "http://127.0.0.1:8188"), "/"),
		ComfyToken:               env("COMFY_TOKEN", ""),
		DriverDir:                env("PC_DRIVER_DIR", ""),
		AnimWorkers:              num("PC_ANIM_WORKERS", 1),
		TranslatorURL:            strings.TrimRight(env("TRANSLATOR_URL", ""), "/"),
		TranslatorToken:          env("TRANSLATOR_TOKEN", ""),
		GlyphsDir:                env("PC_GLYPHS_DIR", ""),
		CockpitUI:                cockpitUI(env("PC_COCKPIT_UI", "svelte")),
		Box:                      env("PC_BOX", "") == "1",
		BoxAutoParty:             env("PC_BOX_AUTOPARTY", "") == "1",
		BoxName:                  env("PC_BOX_NAME", "Party"),
		BoxAudio:                 env("PC_BOX_AUDIO", "") == "1",
		MaxLive:                  min(num("PC_MAX_LIVE", 9), 9),
		StageScale:               flt("PC_STAGE_SCALE", 0.6),
		Moderation:               env("MODERATION", "none"),
		AutoApproveMax:           flt("SFW_AUTO_APPROVE_MAX", 0.15),
		WallOnly:                 env("PC_WALL_ONLY", "") == "1",
		WallFooter:               clip(strings.TrimSpace(env("PC_WALL_FOOTER", "")), 160),
	}
	if c.WallOnly {
		c.Box = false // box mode lets a phone create the first party without the admin token
	}
	return c
}

// Validate refuses combinations that would be unsafe to serve.
func (c Config) Validate() error {
	if c.WallOnly && c.AdminToken == "" {
		return errors.New("PC_WALL_ONLY=1 needs PC_ADMIN_TOKEN")
	}
	return nil
}

func clip(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return string(r[:n])
	}
	return s
}

// cockpitUI accepts "react"; anything else is the default Svelte Cockpit.
func cockpitUI(v string) string {
	if strings.EqualFold(strings.TrimSpace(v), "react") {
		return "react"
	}
	return "svelte"
}

func env(k, def string) string {
	if v, ok := os.LookupEnv(k); ok && v != "" {
		return v
	}
	return def
}

func num(k string, def int) int {
	if n, err := strconv.Atoi(os.Getenv(k)); err == nil && n > 0 {
		return n
	}
	return def
}

func flt(k string, def float64) float64 {
	if f, err := strconv.ParseFloat(os.Getenv(k), 64); err == nil {
		return f
	}
	return def
}

func dur(k string, def time.Duration) time.Duration {
	if d, err := time.ParseDuration(os.Getenv(k)); err == nil && d > 0 {
		return d
	}
	return def
}

func iceServers(v string) json.RawMessage {
	var list []map[string]any
	if err := json.Unmarshal([]byte(v), &list); err != nil {
		slog.Warn("PC_ICE_SERVERS is not a JSON array, ignoring", "err", err)
		return json.RawMessage("[]")
	}
	b, _ := json.Marshal(list)
	return b
}
