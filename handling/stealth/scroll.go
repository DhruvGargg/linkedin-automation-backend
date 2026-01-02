package stealth

import (
	"math/rand"

	"github.com/go-rod/rod"
)

func RandomScroll(page *rod.Page, rng *rand.Rand) error {
	scrollY := rng.Intn(800) + 200
	_, err := page.Eval(`window.scrollBy(0, arguments[0])`, scrollY)
	return err
}
