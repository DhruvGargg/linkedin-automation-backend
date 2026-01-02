package stealth

import (
	"math/rand"
	"time"
)

func HumanDelay(rng *rand.Rand, minMs, maxMs int) {
	if maxMs <= minMs {
		time.Sleep(time.Duration(minMs) * time.Millisecond)
		return
	}

	delay := rng.Intn(maxMs-minMs) + minMs
	time.Sleep(time.Duration(delay) * time.Millisecond)
}
