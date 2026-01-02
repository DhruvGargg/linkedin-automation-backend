package auth

import (
	"fmt"
	"math/rand"
	"time"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/proto"
	st "linkedin-automation/handling/stealth"
)

func Login(page *rod.Page, rng *rand.Rand, email, password string) error {
	// Find and fill username field
	_, err := page.Element("#username")
	if err != nil {
		return fmt.Errorf("failed to find username field: %w", err)
	}

	if err := st.HumanType(page, rng, email); err != nil {
		return fmt.Errorf("failed to type email: %w", err)
	}
	time.Sleep(time.Second)

	// Find and fill password field
	passwordEl, err := page.Element("#password")
	if err != nil {
		return fmt.Errorf("failed to find password field: %w", err)
	}

	if err := passwordEl.Focus(); err != nil {
		return fmt.Errorf("failed to focus password field: %w", err)
	}

	if err := st.HumanType(page, rng, password); err != nil {
		return fmt.Errorf("failed to type password: %w", err)
	}
	time.Sleep(time.Second)

	// Find and click submit button
	submitBtn, err := page.Element("button[type=submit]")
	if err != nil {
		return fmt.Errorf("failed to find submit button: %w", err)
	}

	if err := submitBtn.Click(proto.InputMouseButtonLeft, 1); err != nil {
		return fmt.Errorf("failed to click submit button: %w", err)
	}

	// Wait for login to complete
	time.Sleep(5 * time.Second)

	// Check if login was successful by detecting if still on login page
	hasUsername, _, err := page.Has("#username")
	if err != nil {
		return fmt.Errorf("failed to check login status: %w", err)
	}

	if hasUsername {
		return fmt.Errorf("login failed - still on login page")
	}

	fmt.Println("Login successful")
	return nil
}
