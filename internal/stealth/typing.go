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
		// Lowercase letters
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

		// Uppercase letters (map to lowercase equivalents)
		'A': {'s', 'q', 'w', 'a', 'S', 'Q', 'W'},
		'B': {'v', 'n', 'g', 'h', 'V', 'N', 'G', 'H'},
		'C': {'x', 'v', 'd', 'f', 'X', 'V', 'D', 'F'},
		'D': {'s', 'f', 'e', 'r', 'S', 'F', 'E', 'R'},
		'E': {'w', 'r', 'd', 's', 'W', 'R', 'D', 'S'},
		'F': {'d', 'g', 'r', 't', 'D', 'G', 'R', 'T'},
		'G': {'f', 'h', 't', 'y', 'F', 'H', 'T', 'Y'},
		'H': {'g', 'j', 'y', 'u', 'G', 'J', 'Y', 'U'},
		'I': {'u', 'o', 'k', 'j', 'U', 'O', 'K', 'J'},
		'J': {'h', 'k', 'u', 'i', 'H', 'K', 'U', 'I'},
		'K': {'j', 'l', 'i', 'o', 'J', 'L', 'I', 'O'},
		'L': {'k', 'o', 'p', 'K', 'O', 'P'},
		'M': {'n', 'j', 'k', 'N', 'J', 'K'},
		'N': {'b', 'm', 'h', 'j', 'B', 'M', 'H', 'J'},
		'O': {'i', 'p', 'k', 'l', 'I', 'P', 'K', 'L'},
		'P': {'o', 'l', 'O', 'L'},
		'Q': {'w', 'a', 'W', 'A'},
		'R': {'e', 't', 'd', 'f', 'E', 'T', 'D', 'F'},
		'S': {'a', 'd', 'w', 'e', 'A', 'D', 'W', 'E'},
		'T': {'r', 'y', 'f', 'g', 'R', 'Y', 'F', 'G'},
		'U': {'y', 'i', 'h', 'j', 'Y', 'I', 'H', 'J'},
		'V': {'c', 'b', 'f', 'g', 'C', 'B', 'F', 'G'},
		'W': {'q', 'e', 'a', 's', 'Q', 'E', 'A', 'S'},
		'X': {'z', 'c', 's', 'd', 'Z', 'C', 'S', 'D'},
		'Y': {'t', 'u', 'g', 'h', 'T', 'U', 'G', 'H'},
		'Z': {'x', 'a', 's', 'X', 'A', 'S'},

		// Numbers and their adjacencies
		'1': {'2', 'q', '!'},
		'2': {'1', '3', 'q', 'w', '@'},
		'3': {'2', '4', 'w', 'e', '#'},
		'4': {'3', '5', 'e', 'r', '$'},
		'5': {'4', '6', 'r', 't', '%'},
		'6': {'5', '7', 't', 'y', '^'},
		'7': {'6', '8', 'y', 'u', '&'},
		'8': {'7', '9', 'u', 'i', '*'},
		'9': {'8', '0', 'i', 'o', '('},
		'0': {'9', 'o', 'p', ')'},

		// Common punctuation marks
		'!':  {'1', '2', '@'},
		'@':  {'1', '2', '3', '!'},
		'#':  {'2', '3', '4', '@'},
		'$':  {'3', '4', '5', '#'},
		'%':  {'4', '5', '6', '$'},
		'^':  {'5', '6', '7', '%'},
		'&':  {'6', '7', '8', '^'},
		'*':  {'7', '8', '9', '&'},
		'(':  {'8', '9', '0', '*'},
		')':  {'9', '0', 'o', 'p', '('},
		'-':  {'0', 'p', '[', '='},
		'=':  {'-', '0', 'p', '['},
		'[':  {'p', 'o', ']', '\\'},
		']':  {'[', '\\', 'p', ';'},
		'\\': {'[', ']', ';', '\''},
		';':  {'l', 'k', '\'', '/'},
		'\'': {'l', ';', '/', '/'},
		'/':  {';', '\'', '.', ','},
		'.':  {'/', ',', 'm', 'n'},
		',':  {'.', '/', 'm', 'n'},

		// Space bar adjacencies
		' ': {'c', 'v', 'b', 'n', 'm'},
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
