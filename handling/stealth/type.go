package stealth

import (
	"math/rand"
	"time"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/input"
)

func HumanType(page *rod.Page, rng *rand.Rand, text string) error {
	for _, ch := range text {
		if err := page.Keyboard.Type(input.Key(ch)); err != nil {
			return err
		}
		delay := rng.Intn(120) + 40
		time.Sleep(time.Duration(delay) * time.Millisecond)
	}
	return nil
}
