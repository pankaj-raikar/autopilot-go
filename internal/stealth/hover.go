// Package stealth provides hover simulation.
package stealth

import (
	"context"
	"fmt"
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
		return fmt.Errorf("element has no quads (not visible or not rendered)")
	}

	// Get center of element
	quad := box.Quads[0]
	x := (quad[0] + quad[2] + quad[4] + quad[6]) / 4
	y := (quad[1] + quad[3] + quad[5] + quad[7]) / 4

	// Move to element
	if err := mouse.MoveTo(ctx, page, x, y); err != nil {
		return err
	}

	select {
	case <-time.After(200 * time.Millisecond):
	case <-ctx.Done():
		return ctx.Err()
	}

	return nil
}
