package main

import (
	"context"
	"errors"
	"fmt"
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

type githubCollector interface {
	dashboard.Collector
	RunURLOrigin() string
}

type githubClientFactory func(githubclient.Options) (githubCollector, error)

type collectorSelection struct {
	collector    dashboard.Collector
	source       string
	runURLOrigin string
}

func run() error {
	configuration, err := config.Load(os.Getenv)
	if err != nil {
		return fmt.Errorf("load configuration: %w", err)
	}
	now := time.Now
	selection, err := selectCollector(configuration, now, func(options githubclient.Options) (githubCollector, error) {
		return githubclient.NewClient(options)
	})
	if err != nil {
		return err
	}

	service := dashboard.NewService(selection.collector, configuration.Repositories, selection.source, selection.runURLOrigin, now)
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

	log.Printf("Pipe Pulse starting (profile=%s, source=%s, repositories=%d)", configuration.Profile, selection.source, len(configuration.Repositories))
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

// selectCollector makes profile selection explicit and testable without a
// network. The transitional personal runtime still collects synchronously; a
// later coordinator issue will move collection out of HTTP request handling.
func selectCollector(configuration config.Config, now func() time.Time, newGitHubClient githubClientFactory) (collectorSelection, error) {
	switch configuration.Profile {
	case config.ProfileDemo:
		return collectorSelection{
			collector:    fixture.NewCollector(now),
			source:       "fixture",
			runURLOrigin: "https://github.com",
		}, nil
	case config.ProfilePersonal:
		if newGitHubClient == nil {
			return collectorSelection{}, errors.New("personal profile requires a GitHub client factory")
		}
		client, err := newGitHubClient(githubclient.Options{
			BaseURL:    configuration.GitHubAPIURL,
			WebURL:     configuration.GitHubWebURL,
			APIVersion: configuration.GitHubAPIVersion,
			Token:      configuration.GitHubToken,
			Now:        now,
		})
		if err != nil {
			return collectorSelection{}, fmt.Errorf("initialize personal GitHub collector: %w", err)
		}
		return collectorSelection{
			collector:    client,
			source:       "github",
			runURLOrigin: client.RunURLOrigin(),
		}, nil
	default:
		return collectorSelection{}, fmt.Errorf("unsupported runtime profile %q", configuration.Profile)
	}
}
