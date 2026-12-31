// Command partycockpit runs the whole party: API, WebSocket hub, GPU job
// workers and the embedded Stage/Cockpit/Guest web app, in one binary.
package main

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/lioilsources/PartyCockpit/backend/internal/api"
	"github.com/lioilsources/PartyCockpit/backend/internal/config"
	"github.com/lioilsources/PartyCockpit/backend/internal/djfy"
	"github.com/lioilsources/PartyCockpit/backend/internal/gallery"
	"github.com/lioilsources/PartyCockpit/backend/internal/glyphs"
	"github.com/lioilsources/PartyCockpit/backend/internal/hub"
	"github.com/lioilsources/PartyCockpit/backend/internal/providers"
	"github.com/lioilsources/PartyCockpit/backend/internal/sdnotify"
	"github.com/lioilsources/PartyCockpit/backend/internal/store"
	"github.com/lioilsources/PartyCockpit/backend/internal/subtitles"
	"github.com/lioilsources/PartyCockpit/backend/internal/web"
)

// version is set at build time: -ldflags "-X main.version=…" (make dist).
var version = "dev"

func main() {
	if len(os.Args) > 1 && (os.Args[1] == "-version" || os.Args[1] == "--version") {
		fmt.Println(version)
		return
	}
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stderr, nil)))
	if err := run(); err != nil {
		slog.Error("fatal", "err", err)
		os.Exit(1)
	}
}

func run() error {
	// the release binary on a laptop: .env next to where it is started
	if n, err := config.LoadDotEnv(".env"); err != nil {
		slog.Warn(".env not read", "err", err)
	} else if n > 0 {
		slog.Info("loaded .env", "vars", n)
	}
	cfg := config.Load()
	if err := cfg.Validate(); err != nil {
		return err
	}
	if err := os.MkdirAll(cfg.DataDir, 0o755); err != nil {
		return err
	}
	st, err := store.Open(filepath.Join(cfg.DataDir, "partycockpit.db"))
	if err != nil {
		return err
	}
	defer st.Close()
	cat, err := providers.LoadCatalog()
	if err != nil {
		return err
	}

	cf := providers.Auth{CFClientID: cfg.CFClientID, CFClientSecret: cfg.CFClientSecret}
	aistack := cf
	aistack.Extra = map[string]string{"X-Project": cfg.AiStackProject}

	comfyAuth := providers.Auth{}
	if cfg.ComfyToken != "" {
		comfyAuth.Extra = map[string]string{"Authorization": "Bearer " + cfg.ComfyToken}
	}
	// one client: restyles and animations share ComfyUI's queue (and its upload cache)
	comfy := &providers.Comfy{URL: cfg.ComfyURL, Auth: comfyAuth, DriverDir: cfg.DriverDir}

	var restyler providers.Restyler
	switch cfg.RestyleProvider {
	case "comfy":
		restyler = comfy
	case "restyler":
		a := cf
		a.Extra = map[string]string{"Authorization": "app " + cfg.RestylerToken, "X-User": cfg.RestylerUser}
		restyler = &providers.RestylerBackend{URL: cfg.RestylerURL, Auth: a}
	case "kontext":
		restyler = &providers.Kontext{URL: cfg.AiStackURL, Auth: aistack}
	default:
		restyler = &providers.Mock{Delay: 3 * time.Second}
	}
	var subs *subtitles.Client
	if cfg.TranslatorURL != "" {
		subs = &subtitles.Client{URL: cfg.TranslatorURL, Token: cfg.TranslatorToken}
	}
	var sheets *glyphs.Set
	if cfg.GlyphsDir != "" {
		if sheets, err = glyphs.Load(cfg.GlyphsDir); err != nil {
			slog.Warn("handwriting off", "err", err)
		}
	}
	var animator providers.Animator
	switch cfg.AnimateProvider {
	case "comfy":
		animator = comfy
	case "restyler":
		a := cf
		a.Extra = map[string]string{"Authorization": "app " + cfg.RestylerToken, "X-User": cfg.RestylerUser}
		animator = providers.RestylerAnimator{R: &providers.RestylerBackend{URL: cfg.RestylerURL, Auth: a}}
	default:
		animator = providers.MockAnimator{Delay: 4 * time.Second}
	}
	var classifier providers.Classifier = providers.NoClassifier{}
	if cfg.Moderation == "aistack" {
		classifier = &providers.WD14{URL: cfg.AiStackURL, Auth: aistack}
	}

	srv := &api.Server{
		Cfg: cfg, Store: st, Hub: hub.New(),
		Gallery:  gallery.New(cfg.GalleryURL, filepath.Join(cfg.DataDir, "gallery-cache"), cfg.GalleryAllowUnclassified, cf.Headers()),
		DJfy:     djfy.New(cfg.DJfyURL),
		Catalog:  cat,
		Restyler: restyler, Animator: animator, Classifier: classifier,
		Subtitles: subs, Glyphs: sheets, Version: version,
		Web: web.FS(),
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := srv.Init(ctx); err != nil {
		return err
	}
	if cfg.AdminToken == "" {
		slog.Warn("PC_ADMIN_TOKEN is empty: anyone on the network can create parties")
	}

	hs := &http.Server{Addr: cfg.Addr, Handler: srv.Routes(), ReadHeaderTimeout: 10 * time.Second}
	go func() {
		<-ctx.Done()
		sctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		hs.Shutdown(sctx)
	}()
	slog.Info("partycockpit listening", "version", version, "addr", cfg.Addr, "public", cfg.PublicURL, "restyle", restyler.Name(), "animate", animator.Name(), "moderation", cfg.Moderation, "web", srv.Web != nil)
	if cfg.TLSCert != "" {
		ts := &http.Server{Addr: cfg.TLSAddr, Handler: hs.Handler, ReadHeaderTimeout: 10 * time.Second}
		go func() {
			<-ctx.Done()
			ts.Close()
		}()
		go func() {
			slog.Info("https listening", "addr", cfg.TLSAddr)
			if err := ts.ListenAndServeTLS(cfg.TLSCert, cfg.TLSKey); err != nil && err != http.ErrServerClosed {
				slog.Error("https", "err", err)
			}
		}()
	}
	ln, err := net.Listen("tcp", cfg.Addr)
	if err != nil {
		return err
	}
	if !cfg.Box && !cfg.WallOnly {
		fmt.Fprintf(os.Stderr, "\nPartyCockpit běží: otevři %s\n", srv.StartURL())
		if cfg.PublicURL == "" {
			fmt.Fprintf(os.Stderr, "Telefony: %s (QR na plátně tam vede)\n\n", srv.LANURL())
		}
	}
	// under systemd (party box): ready once we listen, watchdog while the DB answers
	sdnotify.Notify("READY=1")
	go sdnotify.Watchdog(ctx, func(c context.Context) bool { return st.Ping(c) == nil })
	if err := hs.Serve(ln); err != nil && err != http.ErrServerClosed {
		return err
	}
	sdnotify.Notify("STOPPING=1")
	return nil
}
