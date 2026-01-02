package main

import (
	"context"
	"fmt"
	"math/rand"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/launcher"
	"github.com/go-rod/rod/lib/proto"
	"github.com/go-rod/stealth"

	st "linkedin-automation/handling/stealth"
	"linkedin-automation/shutdown/auth"
	"linkedin-automation/shutdown/config"
	"linkedin-automation/shutdown/logger"
)

func main() {
	// Initialize random number generator
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))

	logger.Info("Starting LinkedIn Automation POC")

	// Load configuration
	cfg := config.Load()
	if cfg.Email == "" || cfg.Password == "" {
		logger.Error("Missing environment variables: LINKEDIN_EMAIL or LINKEDIN_PASSWORD")
		return
	}

	// Start browser with proper cleanup
	u := launcher.New().Leakless(false).MustLaunch()
	browser := rod.New().ControlURL(u).MustConnect()
	defer func() {
		if err := browser.Close(); err != nil {
			logger.Error("Failed to close browser: " + err.Error())
		}
	}()

	// Create stealth page
	page := stealth.MustPage(browser)
	// Set viewport
	if err := page.SetViewport(&proto.EmulationSetDeviceMetricsOverride{
		Width:  1280 + rng.Intn(200),
		Height: 800 + rng.Intn(200),
	}); err != nil {
		logger.Error("Failed to set viewport: " + err.Error())
		return
	}

	logger.Info("Opening LinkedIn login page")
	if err := page.Navigate("https://www.linkedin.com/login"); err != nil {
		logger.Error("Failed to navigate to login page: " + err.Error())
		return
	}
	if err := page.WaitLoad(); err != nil {
		logger.Error("Failed to wait for page load: " + err.Error())
		return
	}

	st.HumanDelay(rng, 1200, 2200)

	// Attempt login
	logger.Info("Attempting login")
	if err := auth.Login(page, rng, cfg.Email, cfg.Password); err != nil {
		logger.Error("Login failed: " + err.Error())
		return
	}

	// Simulate human behavior
	logger.Info("Simulating human behavior")

	st.RandomScroll(page, rng)
	st.HumanDelay(rng, 1000, 2000)
	st.RandomScroll(page, rng)

	// Hover over random element
	els, err := page.Elements("a")
	if err != nil {
		logger.Error("Failed to get elements: " + err.Error())
	} else if len(els) > 0 {
		if err := st.HoverAndClick(els[rng.Intn(len(els))]); err != nil {
			logger.Error("Failed to hover and click: " + err.Error())
		}
	}

	// Rate limit demo
	if st.CanSendConnection() {
		logger.Info("Daily limit allows action (demo only)")
		st.IncrementConnections()
	}

	logger.Info("Automation flow completed (POC)")

	// Graceful shutdown
	fmt.Println("Press CTRL+C to exit")
	waitForShutdown(browser)
}

func waitForShutdown(browser *rod.Browser) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(sigChan)

	select {
	case <-sigChan:
		logger.Info("Shutting down gracefully...")
	case <-ctx.Done():
		logger.Info("Context cancelled")
	}

	if err := browser.Close(); err != nil {
		logger.Error("Failed to close browser during shutdown: " + err.Error())
	}
}
