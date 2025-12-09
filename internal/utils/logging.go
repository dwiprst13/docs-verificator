package utils

import (
	"encoding/json"
	"fmt"
	"os"
	"time"
)

type LogEntry struct {
	Level   string                 `json:"level"`
	Time    string                 `json:"time"`
	Event   string                 `json:"event"`
	Message string                 `json:"message,omitempty"`
	Fields  map[string]interface{} `json:"fields,omitempty"`
}

func log(level, event string, msg string, fields map[string]interface{}) {
	entry := LogEntry{
		Level:   level,
		Time:    time.Now().Format(time.RFC3339),
		Event:   event,
		Message: msg,
		Fields:  fields,
	}
	b, err := json.Marshal(entry)
	if err != nil {
		fmt.Fprintf(os.Stderr, "log marshal error: %v\n", err)
		return
	}
	fmt.Println(string(b))
}

func Info(event string, fields map[string]interface{}) {
	log("INFO", event, "", fields)
}

func Error(event string, err error, fields map[string]interface{}) {
	if fields == nil {
		fields = map[string]interface{}{}
	}
	fields["error"] = err.Error()
	log("ERROR", event, "", fields)
}
