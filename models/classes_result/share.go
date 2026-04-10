package classes_result

import (
	"XemTheThao/models/classes"
)

type ShareResult struct {
	Channel  classes.Channel   `json:"channel"`
	Provider *classes.Provider `json:"provider,omitempty"`
}
