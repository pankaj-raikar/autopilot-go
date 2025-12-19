// Package stealth provides realistic typing simulation.
package stealth

import (
	"context"
	"math/rand"
	"time"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/input"
	"github.com/pankajraikar/autopilot/config"
)

// TypingSimulator simulates human-like typing.
type TypingSimulator struct {
	config *config.StealthConfig
}

// NewTypingSimulator creates a new typing simulator.
func NewTypingSimulator(cfg *config.StealthConfig) *TypingSimulator {
	if cfg == nil {
		panic("cfg cannot be nil")
	}
	if cfg.TypingSpeedMax <= cfg.TypingSpeedMin {
		panic("TypingSpeedMax must be greater than TypingSpeedMin")
	}
	return &TypingSimulator{config: cfg}
}

// Type types text with realistic delays and occasional typos.
func (t *TypingSimulator) Type(ctx context.Context, page *rod.Page, text string) error {
	keyboard := page.Keyboard

	for _, char := range text {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		// Occasional typo
		if rand.Float64() < t.config.TypoProbability {
			// Type wrong character
			wrongChar := t.getAdjacentKey(char)
			if err := keyboard.Type(input.Key(wrongChar)); err != nil {
				return err
			}
			if err := t.sleep(ctx, t.getKeystrokeDelay()); err != nil {
				return err
			}

			// Backspace
			if err := keyboard.Type(input.Backspace); err != nil {
				return err
			}
			if err := t.sleep(ctx, t.getKeystrokeDelay()); err != nil {
				return err
			}
		}

		// Type correct character
		if err := keyboard.Type(input.Key(char)); err != nil {
			return err
		}
		if err := t.sleep(ctx, t.getKeystrokeDelay()); err != nil {
			return err
		}
	}

	return nil
}

// getKeystrokeDelay returns delay between keystrokes.
func (t *TypingSimulator) getKeystrokeDelay() time.Duration {
	min := t.config.TypingSpeedMin
	max := t.config.TypingSpeedMax
	if max <= min {
		return time.Duration(min) * time.Millisecond
	}
	delay := min + rand.Intn(max-min)
	return time.Duration(delay) * time.Millisecond
}

// getAdjacentKey returns a key adjacent to the given key.
func (t *TypingSimulator) getAdjacentKey(char rune) rune {
	adjacentKeys := map[rune][]rune{
		'a': {'s', 'q', 'w'},
		'b': {'v', 'n', 'g', 'h'},
		'c': {'x', 'v', 'd', 'f'},
		'd': {'s', 'f', 'e', 'r'},
		'e': {'w', 'r', 'd', 's'},
		'f': {'d', 'g', 'r', 't'},
		'g': {'f', 'h', 't', 'y'},
		'h': {'g', 'j', 'y', 'u'},
		'i': {'u', 'o', 'k', 'j'},
		'j': {'h', 'k', 'u', 'i'},
		'k': {'j', 'l', 'i', 'o'},
		'l': {'k', 'o', 'p'},
		'm': {'n', 'j', 'k'},
		'n': {'b', 'm', 'h', 'j'},
		'o': {'i', 'p', 'k', 'l'},
		'p': {'o', 'l'},
		'q': {'w', 'a'},
		'r': {'e', 't', 'd', 'f'},
		's': {'a', 'd', 'w', 'e'},
		't': {'r', 'y', 'f', 'g'},
		'u': {'y', 'i', 'h', 'j'},
		'v': {'c', 'b', 'f', 'g'},
		'w': {'q', 'e', 'a', 's'},
		'x': {'z', 'c', 's', 'd'},
		'y': {'t', 'u', 'g', 'h'},
		'z': {'x', 'a', 's'},
	}

	if adjacent, ok := adjacentKeys[char]; ok && len(adjacent) > 0 {
		return adjacent[rand.Intn(len(adjacent))]
	}
	return char
}

// sleep sleeps for the given duration or until context is cancelled.
func (t *TypingSimulator) sleep(ctx context.Context, d time.Duration) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(d):
		return nil
	}
}
