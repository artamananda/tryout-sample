// cpns-sync serves the CPNS 2026 formation data for the TELISIK landing page.
//
// It downloads the SSCASN BKN formation list (~55 MB) on its own machine,
// turns it into a compact form (~250 KB gzip) and serves it to browsers,
// which keep it in IndexedDB. The last good copy is kept in Postgres.
// See README.md for setup.
package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

var version = "dev" // set at build time: -ldflags "-X main.version=1.0.0"

func main() {
	log.SetFlags(log.LstdFlags | log.Lmsgprefix)
	log.SetPrefix("cpns-sync ")
	if len(os.Args) > 1 && os.Args[1] == "version" {
		os.Stdout.WriteString(version + "\n")
		return
	}

	cfg, err := loadConfig()
	if err != nil {
		log.Fatal(err)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	store, err := openStore(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("database: %v", err)
	}
	defer store.Close()

	service := &Service{Store: store, SourceURL: cfg.SourceURL, Interval: cfg.RefreshInterval}
	if err := service.Load(ctx); err != nil {
		log.Printf("loading saved copy failed: %v", err)
	} else if st := service.Status(); st.Ready {
		log.Printf("loaded saved copy: %d formasi, version %s, fetched %s", st.TotalFormasi, st.Version, st.FetchedAt.Format(time.RFC3339))
	}
	if service.Stale() {
		service.RefreshInBackground()
	}
	go func() {
		ticker := time.NewTicker(cfg.RefreshInterval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				service.RefreshInBackground()
			}
		}
	}()

	server := &http.Server{
		Addr:              cfg.Addr,
		Handler:           (&Server{Service: service, Store: store, Config: cfg}).Handler(),
		ReadHeaderTimeout: 10 * time.Second,
		WriteTimeout:      5 * time.Minute, // a manual refresh can take a while
		IdleTimeout:       2 * time.Minute,
	}
	go func() {
		<-ctx.Done()
		shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		server.Shutdown(shutdown)
	}()
	log.Printf("version %s listening on %s (source %s, refresh every %s)", version, cfg.Addr, cfg.SourceURL, cfg.RefreshInterval)
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
	log.Print("stopped")
}
