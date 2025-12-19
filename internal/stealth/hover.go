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
	// Get center of element
	quad := box.Quads[0]
	x := (quad[0] + quad[2] + quad[4] + quad[6]) / 4
	y := (quad[1] + quad[3] + quad[5] + quad[7]) / 4

	// Move to element
	if err := mouse.MoveTo(ctx, page, x, y); err != nil {
		return err
	}

	// Brief pause to simulate reading
	time.Sleep(200 * time.Millisecond)

	return nil
}
