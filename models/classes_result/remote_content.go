package classes_result

import "XemTheThao/models/classes"

type RemoteContentResult struct {
	Streams []classes.Stream `json:"streams"`
}
