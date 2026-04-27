package report

import (
	"encoding/json"

	"github.com/orange-dot/balkan-devops-agent/internal/engine"
)

// JSON renders an audit result as stable indented JSON.
func JSON(result *engine.Result) ([]byte, error) {
	return json.MarshalIndent(result, "", "  ")
}
