package main

import (
	"context"
	"flag"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/Bz-Lxt/blobdiff/config"
	"github.com/Bz-Lxt/blobdiff/engine"
	"github.com/Bz-Lxt/blobdiff/httpapi"
)

func main() {
	var (
		dir  = flag.String("data", "data", "data directory")
		addr = flag.String("addr", ":8080", "listen address")
		port = flag.Int("port", 18107, "host-facing port reported on the ops page")
	)
	flag.Parse()
	cfg, err := config.Normalize(config.FromEnv(config.Config{Dir: *dir, Addr: *addr, Port: *port}))
	if err != nil {
		log.Fatal(err)
	}
	eng, err := engine.Open(cfg)
	if err != nil {
		log.Fatal(err)
	}
	defer eng.Close()
	srv := httpapi.New(eng, cfg.Addr)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		<-ctx.Done()
		_ = srv.Shutdown(context.Background())
	}()
	log.Printf("blobdiff listen %s data=%s port=%d", cfg.Addr, cfg.Dir, cfg.Port)
	if err := srv.ListenAndServe(); err != nil {
		log.Print(err)
	}
}
