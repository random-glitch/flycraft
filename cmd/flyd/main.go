package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
)

func learningParams(bundle string) (int64, int64) {
	kDep, lam := int64(4971), int64(655)
	if bundle == "" {
		return kDep, lam
	}
	raw, err := os.ReadFile(filepath.Join(bundle, "meta.json"))
	if err != nil {
		return kDep, lam
	}
	var meta struct {
		KDepQ int64 `json:"k_dep_q"`
		LamQ  int64 `json:"lam_q"`
	}
	if json.Unmarshal(raw, &meta) == nil {
		if meta.KDepQ > 0 {
			kDep = meta.KDepQ
		}
		if meta.LamQ > 0 {
			lam = meta.LamQ
		}
	}
	return kDep, lam
}

func main() {
	brainChoice := flag.String("brain", "sim", "brain backend: card or sim")
	listen := flag.String("listen", "localhost:0", "TCP listen address")
	bundle := flag.String("bundle", os.Getenv("FLYCRAFT_BUNDLE"), "wiring bundle directory")
	resource := flag.String("resource", os.Getenv("FLYCRAFT_PCI_RESOURCE"), "PCIe BAR0 resource0 path")
	steps := flag.Int("steps", defaultSteps, "default brain steps per tick")
	budget := flag.Duration("tick-budget", defaultBudget, "tick duration reported as late")
	kDepFlag := flag.Int64("k-dep", 0, "learning depression constant (default from bundle metadata)")
	lamFlag := flag.Int64("lam", 0, "learning recovery constant (default from bundle metadata)")
	flag.Parse()

	if *brainChoice != "card" && *brainChoice != "sim" {
		log.Fatalf("-brain must be card or sim, got %q", *brainChoice)
	}
	kDep, lam := learningParams(*bundle)
	flag.Visit(func(f *flag.Flag) {
		switch f.Name {
		case "k-dep":
			kDep = *kDepFlag
		case "lam":
			lam = *lamFlag
		}
	})

	var engine liveEngine
	var err error
	if *brainChoice == "sim" {
		engine, err = newSimEngine(*bundle)
	} else {
		engine, err = newCardEngine(*resource, *bundle, kDep, lam)
	}
	if err != nil {
		log.Fatal(err)
	}
	svc := newService(engine, kDep, lam, *steps, *budget)
	srv := newServer(svc)
	listener, err := net.Listen("tcp", *listen)
	if err != nil {
		_ = svc.close()
		log.Fatal(err)
	}
	log.Printf("flyd listening on %s (brain=%s)", listener.Addr(), *brainChoice)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		<-ctx.Done()
		_ = srv.Close()
	}()
	if err := srv.Serve(listener); err != nil && ctx.Err() == nil {
		_ = svc.close()
		log.Fatal(err)
	}
	if err := svc.close(); err != nil {
		log.Print(fmt.Errorf("close brain: %w", err))
	}
}
