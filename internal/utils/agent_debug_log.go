package utils

import (
	"encoding/json"
	"os"
	"time"
)

// #region agent log
func AgentDebugLog(location, message, hypothesisID, runID string, data map[string]interface{}) {
	payload := map[string]interface{}{
		"sessionId":    "6807bd",
		"timestamp":    time.Now().UnixMilli(),
		"location":     location,
		"message":      message,
		"hypothesisId": hypothesisID,
		"runId":        runID,
		"data":         data,
	}
	line, err := json.Marshal(payload)
	if err != nil {
		return
	}
	f, err := os.OpenFile("debug-6807bd.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return
	}
	defer f.Close()
	_, _ = f.Write(append(line, '\n'))
}

// #endregion
