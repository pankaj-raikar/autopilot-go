// Package messaging provides message templates.
package messaging

import (
	"fmt"
	"sort"
	"strings"
	"sync"
)

// TemplateManager manages message templates.
type TemplateManager struct {
	mu        sync.RWMutex
	templates map[string]string
}

// NewTemplateManager creates a new template manager.
func NewTemplateManager() *TemplateManager {
	tm := &TemplateManager{
		templates: make(map[string]string),
	}

	// Add default templates
	tm.AddTemplate("connection", `Hi {{name}},

I came across your profile and was impressed by your work at {{company}}. I'd love to connect and learn more about your experience in the industry.

Best regards`)

	tm.AddTemplate("followup", `Hi {{name}},

Thanks for connecting! I noticed you're working at {{company}} and thought it would be great to learn more about what you're working on.

Would you be open to a brief chat sometime?

Best`)

	tm.AddTemplate("introduction", `Hello {{name}},

I hope this message finds you well. I'm reaching out because I'm interested in {{company}} and the work your team is doing.

Would love to connect and discuss potential synergies.

Cheers`)

	return tm
}

// AddTemplate adds a new template.
func (t *TemplateManager) AddTemplate(name, content string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.templates[name] = content
}

// GetTemplate returns a template by name.
func (t *TemplateManager) GetTemplate(name string) (string, bool) {
	tmpl, ok := t.templates[name]
	return tmpl, ok
}

// Render renders a template with variables.
func (t *TemplateManager) Render(name string, vars map[string]string) (string, error) {
	tmpl, ok := t.templates[name]
	if !ok {
		return "", fmt.Errorf("template not found: %s", name)
	}

	// Find all placeholders in template
	requiredVars := findPlaceholders(tmpl)
	for _, required := range requiredVars {
		if _, ok := vars[required]; !ok {
			return "", fmt.Errorf("missing required variable: %s", required)
		}
	}
	result := tmpl
	for key, value := range vars {
		placeholder := "{{" + key + "}}"
		result = strings.ReplaceAll(result, placeholder, value)
	}

	return result, nil
}

func findPlaceholders(tmpl string) []string {
	var placeholders []string
	for i := 0; i < len(tmpl)-1; i++ {
		if tmpl[i] == '{' && tmpl[i+1] == '{' {
			end := strings.Index(tmpl[i+2:], "}}")
			if end != -1 {
				placeholders = append(placeholders, tmpl[i+2:i+2+end])
				i += end + 3
			}
		}
	}
	return placeholders
}

// ListTemplates returns all template names.
func (t *TemplateManager) ListTemplates() []string {
	names := make([]string, 0, len(t.templates))
	for name := range t.templates {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// RemoveTemplate removes a template.
func (t *TemplateManager) RemoveTemplate(name string) {
	delete(t.templates, name)
}

// UpdateTemplate updates an existing template.
func (t *TemplateManager) UpdateTemplate(name, content string) error {
	if _, ok := t.templates[name]; !ok {
		return fmt.Errorf("template not found: %s", name)
	}
	t.templates[name] = content
	return nil
}
