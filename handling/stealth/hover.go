package stealth

import (
	"time"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/proto"
)

func HoverAndClick(el *rod.Element) error {
	if err := el.Hover(); err != nil {
		return err
	}

	time.Sleep(time.Millisecond * 400)

	if err := el.Click(proto.InputMouseButtonLeft, 1); err != nil {
		return err
	}

	return nil
}
