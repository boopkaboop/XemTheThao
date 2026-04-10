package classes_result

import "XemTheThao/models/classes"

type RemoteRelatedResult struct {
	Channels []classes.Channel `json:"channels"`
}
