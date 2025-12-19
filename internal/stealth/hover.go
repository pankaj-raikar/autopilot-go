// Package stealth provides hover simulation.
package stealth

import (
	"context"
	"time"

	"github.com/go-rod/rod"
)

// Hover hovers over an element naturally.
func Hover(ctx context.Context, page *rod.Page, el *rod.Element, mouse *MouseSimulator) error {
	box, err := el.Shape()
	if err != nil {
		return err
	}
	if len(box.Quads) == 0 {
		return nil
	}

	// Get center of element
	x := box.Quads[0][0]
	y := box.Quads[0][1]

	// Move to element
	if err := mouse.MoveTo(ctx, page, x, y); err != nil {
		return err
	}

	// Brief pause to simulate reading
	time.Sleep(200 * time.Millisecond)

	return nil
}
