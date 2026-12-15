package main

import (
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"os"
	"sync"

	"sync/atomic"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"github.com/rhnvrm/exchange-circulars/internal/gitsync"

	"github.com/rhnvrm/exchange-circulars/internal/render"
	"github.com/rhnvrm/exchange-circulars/internal/scheduler"
	"github.com/rhnvrm/exchange-circulars/internal/search"
	"github.com/rhnvrm/exchange-circulars/internal/templates"
	"github.com/rhnvrm/exchange-circulars/static"
)

// Build information - injected via ldflags
var buildString = "dev"

func main() {
	// Configuration
	addr := getEnv("ADDR", ":8080")
	contentDir := getEnv("CONTENT_DIR", "./hugo-site/content")
	baseURL := getEnv("BASE_URL", "http://localhost:8080")

	// Git sync configuration
	gitRepoURL := getEnv("GIT_REPO_URL", "")
	gitDataPath := getEnv("GIT_DATA_PATH", "/tmp/exchange-circulars-data")
	gitBranch := getEnv("GIT_BRANCH", "master")
	syncInterval := getEnv("SYNC_INTERVAL", "@every 1h")

	log.Printf("Starting exchangecirculars.com Server (Build: %s)...", buildString)

	// Initialize template renderer
	tmplRenderer, err := templates.NewRenderer()
	if err != nil {
		log.Fatalf("Failed to initialize templates: %v", err)
	}

	markdown := render.NewMarkdown()

	indexDir := getEnv("SEARCH_INDEX_DIR", "./app-data/search")
	var currentState atomic.Pointer[appState]
	var readers sync.RWMutex
	var syncInFlight atomic.Bool

	buildAndSwapState := func(contentPath string) (*appState, error) {
		log.Printf("Building content state from %s...", contentPath)
		start := time.Now()

		state, err := buildAppState(contentPath, markdown)
		if err != nil {
			return nil, err
		}

		old := currentState.Load()
		var previous *search.Index
		if old != nil && old.index.TotalCount > 0 && state.index.TotalCount == 0 {
			return nil, fmt.Errorf("refusing to replace a populated archive with an empty snapshot")
		}
		if old != nil {
			previous = old.search
		}
		state.search, err = search.Open(indexDir, state.allCirculars, previous)
		if err != nil {
			return nil, err
		}
		// Search requests hold a read lock only while reading the index.
		readers.Lock()
		currentState.Store(state)
		readers.Unlock()
		if previous != nil && !previous.Shares(state.search) {
			previous.Retire()
		}
		log.Printf("Content state ready: %d circulars in %v", state.index.TotalCount, time.Since(start))
		return state, nil
	}

	getState := func(w http.ResponseWriter) *appState {
		state := currentState.Load()
		if state == nil {
			http.Error(w, "Content state unavailable", http.StatusServiceUnavailable)
			return nil
		}
		return state
	}

	// Initialize git sync if configured
	var gitSync *gitsync.SyncManager
	var sched *scheduler.Scheduler

	if gitRepoURL != "" {
		log.Printf("Git sync mode enabled: %s -> %s", gitRepoURL, gitDataPath)

		gitSync = gitsync.NewSyncManager(gitRepoURL, gitDataPath)
		gitSync.SetBranch(gitBranch)

		// Clone repository on startup
		_, err = gitSync.Clone()
		if err != nil {
			log.Fatalf("Failed to clone git repository: %v", err)
		}

		// Use git-synced content path
		contentDir = gitSync.ContentPath()
	}

	// Initial state build
	_, err = buildAndSwapState(contentDir)
	if err != nil {
		log.Fatalf("Failed to build content state: %v", err)
	}

	if gitSync != nil {
		// Start scheduler for periodic sync after initial state/search setup
		sched = scheduler.New()
		retryBuild := false
		if err := sched.AddSyncJob(syncInterval, func() {
			if !syncInFlight.CompareAndSwap(false, true) {
				log.Println("Scheduled sync skipped: previous run still in progress")
				return
			}
			defer syncInFlight.Store(false)

			changed, err := gitSync.Pull()
			if err != nil {
				log.Printf("Scheduled sync error: %v", err)
				return
			}
			if !changed && !retryBuild {
				return
			}

			_, err = buildAndSwapState(gitSync.ContentPath())
			retryBuild = err != nil
			if err != nil {
				log.Printf("Error rebuilding content state after sync: %v", err)
				return
			}

		}); err != nil {
			log.Printf("Warning: Failed to add sync job: %v", err)
		}
		sched.Start()
		defer sched.Stop()
	}

	// Setup router
	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Compress(5))

	// Static files (embedded in binary)
	cssFS, _ := fs.Sub(static.Files, "css")
	r.Handle("/css/*", http.StripPrefix("/css/", http.FileServer(http.FS(cssFS))))

	r.NotFound(func(w http.ResponseWriter, r *http.Request) { missingPage(w, r, tmplRenderer) })
	registerRoutes(r, tmplRenderer, baseURL, &currentState, &readers)

	for _, path := range []string{"/tags/", "/stocks/"} {
		r.Get(path, func(w http.ResponseWriter, r *http.Request) {
			if state := getState(w); state != nil {
				if err := renderDirectory(w, r, tmplRenderer, baseURL, state); err != nil {
					log.Print(err)
				}
			}
		})
	}

	r.Get("/feeds/", func(w http.ResponseWriter, r *http.Request) {
		data := map[string]interface{}{
			"Title":   "RSS feeds",
			"Sources": sources, "Topics": topics,
			"Feeds": []struct{ Label, Query string }{
				{"All notices", ""},
				{"High impact", "?impact=high"},
				{"Mutual funds", "?tag=mutual-fund"},
				{"Surveillance measures", "?tag=asm"},
				{"Settlement holidays", "?tag=settlement-holiday"},
				{"Margin collection", "?tag=margin-collection"},
				{"Corporate actions", "?category=corporate-actions"},
			},
			"BaseURL": baseURL,
			"Path":    "/feeds/",
		}

		if err := tmplRenderer.Render(w, "page-feeds", data); err != nil {
			log.Printf("Error rendering template: %v", err)
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		}
	})

	r.Get("/circulars/{source}/{year}/{slug}/", func(w http.ResponseWriter, r *http.Request) {
		state := getState(w)
		if state == nil {
			return
		}

		source := chi.URLParam(r, "source")
		year := chi.URLParam(r, "year")
		slug := chi.URLParam(r, "slug")

		pathKey := fmt.Sprintf("%s/%s/%s", source, year, slug)
		circularID, ok := state.index.ByPath[pathKey]
		if !ok {
			missingPage(w, r, tmplRenderer)
			return
		}

		circular, ok := state.circularByID[circularID]
		if !ok {
			http.Error(w, "Error loading circular", http.StatusInternalServerError)
			return
		}

		data := map[string]interface{}{
			"Related":  state.related(circular),
			"Title":    circular.Title,
			"BaseURL":  baseURL,
			"Path":     circular.Permalink(),
			"Circular": circular,
		}

		if err := tmplRenderer.Render(w, "page-circular", data); err != nil {
			log.Printf("Error rendering template: %v", err)
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		}
	})

	// Health check
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		state := getState(w)
		if state == nil {
			return
		}
		fmt.Fprintf(w, "OK - %d circulars indexed (Build: %s)\n", state.index.TotalCount, buildString)
	})

	// Start server
	log.Printf("Server starting on %s (base URL: %s)", addr, baseURL)
	log.Printf("Try: http://localhost%s", addr)
	if err := http.ListenAndServe(addr, r); err != nil {
		log.Fatal(err)
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
