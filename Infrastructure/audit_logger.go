package infrastructure

import (
	"encoding/json"
	"fmt"
	"time"
)

// LogAudit writes a simple audit line to stdout. It intentionally avoids
// importing repositories to prevent import cycles. For production you may
// want to persist audit events to a database or external system.
func LogAudit(action, userID string, details interface{}) {
	payload, _ := json.Marshal(details)
	fmt.Printf("[AUDIT] %s | action=%s user=%s details=%s\n", time.Now().Format(time.RFC3339), action, userID, string(payload))
}
