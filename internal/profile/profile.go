package profile

import (
	"fmt"
	"sort"
)

// Profile captures audit defaults for a workflow.
type Profile struct {
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Agents      []string `json:"agents"`
	FailOn      string   `json:"fail_on"`
	Format      string   `json:"format"`
	MaxBytes    int64    `json:"max_bytes"`
	SaveRun     bool     `json:"save_run"`
}

var builtins = map[string]Profile{
	"local": {
		Name:        "local",
		Description: "Fast local scan that reports findings without failing the command.",
		FailOn:      "never",
		Format:      "markdown",
		MaxBytes:    1024 * 1024,
		SaveRun:     false,
	},
	"pr": {
		Name:        "pr",
		Description: "Pull-request scan with high-severity blocking and persisted artifacts.",
		FailOn:      "high",
		Format:      "markdown",
		MaxBytes:    1024 * 1024,
		SaveRun:     true,
	},
	"ci": {
		Name:        "ci",
		Description: "CI-oriented scan with machine-readable output and persisted artifacts.",
		FailOn:      "high",
		Format:      "json",
		MaxBytes:    1024 * 1024,
		SaveRun:     true,
	},
	"strict": {
		Name:        "strict",
		Description: "Strict scan that blocks on medium and higher findings.",
		FailOn:      "medium",
		Format:      "markdown",
		MaxBytes:    1024 * 1024,
		SaveRun:     true,
	},
}

// Resolve returns a built-in profile by name.
func Resolve(name string) (Profile, error) {
	if name == "" {
		name = "local"
	}
	if p, ok := builtins[name]; ok {
		return p, nil
	}
	return Profile{}, fmt.Errorf("unknown profile %q; known profiles: %v", name, Names())
}

// Names returns built-in profile names.
func Names() []string {
	names := make([]string, 0, len(builtins))
	for name := range builtins {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}
