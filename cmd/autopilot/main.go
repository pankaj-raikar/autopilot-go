// Package main provides CLI entry point for autopilot.
package main

import (
	"context"
	"flag"
	"os"
	"os/signal"
	"syscall"

	"github.com/go-rod/rod"
	"github.com/pankajraikar/autopilot/config"
	"github.com/pankajraikar/autopilot/internal/auth"
	"github.com/pankajraikar/autopilot/internal/browser"
	"github.com/pankajraikar/autopilot/internal/connection"
	"github.com/pankajraikar/autopilot/internal/messaging"
	"github.com/pankajraikar/autopilot/internal/search"
	"github.com/pankajraikar/autopilot/internal/stealth"
	"github.com/pankajraikar/autopilot/internal/storage"
	"github.com/pankajraikar/autopilot/pkg/logger"
)

func main() {
	// Parse command line flags
	configPath := flag.String("config", "config.yaml", "Path to config file")
	headless := flag.Bool("headless", false, "Run in headless mode")
	debug := flag.Bool("debug", false, "Enable debug logging")
	command := flag.String("cmd", "search", "Command: search, connect, message")
	keywords := flag.String("keywords", "", "Search keywords")
	maxResults := flag.Int("max", 10, "Maximum results to process")
	flag.Parse()

	// Initialize logger
	logLevel := "info"
	if *debug {
		logLevel = "debug"
	}
	log := logger.New(logLevel, "console")
	log.Info("Starting LinkedIn Autopilot")

	// Load configuration
	cfg, err := config.LoadConfig(*configPath)
	if err != nil {
		log.Error("Failed to load config", logger.Err(err))
		// Use defaults if config not found
		cfg = config.Defaults()
		log.Info("Using default configuration")
	}

	// Override headless from flag
	if *headless {
		cfg.LinkedIn.Headless = true
	}

	// Initialize storage
	store, err := storage.NewSQLiteStorage(cfg.Storage.DatabasePath)
	if err != nil {
		log.Error("Failed to initialize storage", logger.Err(err))
		os.Exit(1)
	}
	defer store.Close()

	log.Info("Storage initialized", logger.String("path", cfg.Storage.DatabasePath))

	// Initialize browser
	br, err := browser.NewBrowser(browser.Options{
		Headless: cfg.LinkedIn.Headless,
	})
	if err != nil {
		log.Error("Failed to initialize browser", logger.Err(err))
		os.Exit(1)
	}
	defer br.Close()

	log.Info("Browser initialized", logger.Bool("headless", cfg.LinkedIn.Headless))

	// Create page
	page, err := br.NewPage()
	if err != nil {
		log.Error("Failed to create page", logger.Err(err))
		os.Exit(1)
	}

	// Initialize stealth engine
	engine := stealth.NewEngine(&cfg.Stealth, log)
	log.Info("Stealth engine initialized")

	// Apply fingerprint masking
	ctx := context.Background()
	if err := engine.ApplyFingerprint(ctx, page); err != nil {
		log.Warn("Failed to apply fingerprint", logger.Err(err))
	}

	// Initialize modules
	loginMgr := auth.NewLoginManager(engine)
	sessionMgr := auth.NewSessionManager(cfg.Storage.SessionPath)
	checkpoint := auth.NewCheckpointDetector()
	searcher := search.NewSearcher(engine)
	parser := search.NewParser()
	connector := connection.NewConnector(engine, store)
	messenger := messaging.NewMessenger(engine, store)

	// Handle graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sigChan
		log.Info("Shutting down...")
		br.Close()
		store.Close()
		os.Exit(0)
	}()

	// Try to load existing session
	if sessionMgr.SessionExists("linkedin") {
		log.Info("Loading existing session")
		if err := sessionMgr.LoadSession(page, "linkedin"); err != nil {
			log.Warn("Failed to load session", logger.Err(err))
		}
	}

	// Navigate to LinkedIn
	if err := page.Navigate("https://www.linkedin.com"); err != nil {
		log.Error("Failed to navigate to LinkedIn", logger.Err(err))
		os.Exit(1)
	}

	// Check if logged in
	loggedIn, err := loginMgr.IsLoggedIn(page)
	if err != nil {
		log.Error("Failed to check login status", logger.Err(err))
		os.Exit(1)
	}
	if !loggedIn {
		log.Info("Not logged in, attempting login")

		email := cfg.LinkedIn.Email
		password := cfg.LinkedIn.Password

		if email == "" {
			email = os.Getenv("LINKEDIN_EMAIL")
		}
		if password == "" {
			password = os.Getenv("LINKEDIN_PASSWORD")
		}

		if email == "" || password == "" {
			log.Warn("LinkedIn credentials not configured")
			log.Info("Please login manually in the browser window...")
		} else {
			if err := loginMgr.Login(page, email, password); err != nil {
				log.Error("Login failed", logger.Err(err))
				os.Exit(1)
			}

			// Check for checkpoint
			if cpType, err := checkpoint.DetectCheckpoint(page); err != nil {
				log.Warn("Failed to check for checkpoint", logger.Err(err))
			} else if cpType != auth.CheckpointNone {
				log.Warn("Checkpoint detected", logger.String("type", string(cpType)))
				log.Info("Please resolve checkpoint manually...")
			}

			// Save session
			if err := sessionMgr.SaveSession(page, "linkedin"); err != nil {
				log.Warn("Failed to save session", logger.Err(err))
			}

			log.Info("Login successful")
		}
	}

	// Execute command
	switch *command {
	case "search":
		executeSearch(log, searcher, parser, store, page, *keywords, *maxResults)
	case "connect":
		executeConnect(log, connector, store, page, *maxResults)
	case "message":
		executeMessage(log, messenger, store, page)
	default:
		log.Error("Unknown command", logger.String("command", *command))
		os.Exit(1)
	}

	log.Info("Autopilot completed")
}

func executeSearch(log *logger.Logger, searcher *search.Searcher, parser *search.Parser, store *storage.SQLiteStorage, page *rod.Page, keywords string, maxResults int) {
	log.Info("Executing search", logger.String("keywords", keywords))

	if keywords == "" {
		log.Error("Keywords required for search")
		return
	}

	// Perform search
	params := search.SearchParams{
		Keywords: keywords,
	}

	if err := searcher.Search(page, params); err != nil {
		log.Error("Search failed", logger.Err(err))
		return
	}

	// Parse results
	profiles, err := parser.ParseResults(page)
	if err != nil {
		log.Error("Failed to parse results", logger.Err(err))
		return
	}

	log.Info("Found profiles", logger.Int("count", len(profiles)))

	// Save profiles
	saved := 0
	for i, profile := range profiles {
		if i >= maxResults {
			break
		}
		if err := store.SaveProfile(&profile); err != nil {
			log.Warn("Failed to save profile", logger.String("name", profile.Name))
		} else {
			saved++
		}
	}

	log.Info("Saved profiles", logger.Int("count", saved))
}

func executeConnect(log *logger.Logger, connector *connection.Connector, store *storage.SQLiteStorage, page *rod.Page, maxResults int) {
	log.Info("Executing connect", logger.Int("max", maxResults))

	// Get profiles from storage
	profiles, err := store.GetProfiles(maxResults)
	if err != nil {
		log.Error("Failed to get profiles", logger.Err(err))
		return
	}

	log.Info("Found profiles", logger.Int("count", len(profiles)))

	connected := 0
	for _, profile := range profiles {
		if profile.ConnectionSent {
			continue
		}

		if err := connector.SendConnectionRequest(page, profile, ""); err != nil {
			log.Warn("Failed to connect", logger.String("name", profile.Name), logger.Err(err))
		} else {
			connected++
			profile.ConnectionSent = true
			store.UpdateProfile(&profile)
		}
	}

	log.Info("Connection requests sent", logger.Int("count", connected))
}

func executeMessage(log *logger.Logger, messenger *messaging.Messenger, store *storage.SQLiteStorage, page *rod.Page) {
	log.Info("Executing message")

	// Get profiles to message
	profiles, err := store.GetProfiles(10)
	if err != nil {
		log.Error("Failed to get profiles", logger.Err(err))
		return
	}

	log.Info("Found profiles to message", logger.Int("count", len(profiles)))

	// For now, just log - actual messaging would require a message parameter
	for _, profile := range profiles {
		log.Info("Would message", logger.String("name", profile.Name))
	}
}
