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

	"github.com/akaitigo/pipe-pulse/internal/config"
	"github.com/akaitigo/pipe-pulse/internal/dashboard"
	"github.com/akaitigo/pipe-pulse/internal/fixture"
	githubclient "github.com/akaitigo/pipe-pulse/internal/github"
	"github.com/akaitigo/pipe-pulse/internal/httpapi"
	"github.com/akaitigo/pipe-pulse/internal/webui"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	configuration := config.Load(os.Getenv)
	now := time.Now

	var collector dashboard.Collector
	source := "fixture"
	runURLOrigin := "https://github.com"
	if configuration.GitHubToken == "" {
		collector = fixture.NewCollector(now)
	} else {
		client, err := githubclient.NewClient(githubclient.Options{
			BaseURL:    configuration.GitHubAPIURL,
			WebURL:     configuration.GitHubWebURL,
			APIVersion: configuration.GitHubAPIVersion,
			Token:      configuration.GitHubToken,
			Now:        now,
		})
		if err != nil {
			return err
		}
		collector = client
		source = "github"
		runURLOrigin = client.RunURLOrigin()
	}

	service := dashboard.NewService(collector, configuration.Repositories, source, runURLOrigin, now)
	server := &http.Server{
		Addr:              configuration.Address,
		Handler:           httpapi.NewHandler(service, webui.Handler()),
		ReadHeaderTimeout: 5 * time.Second,
		// Initial serial GitHub collection can exceed the UI's normal refresh
		// interval; leave enough time for a cold multi-repository snapshot.
		WriteTimeout: 2 * time.Minute,
		IdleTimeout:  60 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		<-ctx.Done()
		shutdownContext, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdownContext); err != nil {
			log.Printf("HTTP shutdown: %v", err)
		}
	}()

	log.Printf("Pipe Pulse listening on %s (source=%s, repositories=%d)", configuration.Address, source, len(configuration.Repositories))
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
