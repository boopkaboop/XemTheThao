package classes_result

import (
	"XemTheThao/models/classes"
)

type RemoteSourceResult struct {
	Contents []classes.Content `json:"contents"`
}
