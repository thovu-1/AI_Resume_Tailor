package files

import (
	"encoding/json"
	"os"
)

func SaveJSON(path string, value interface{}) error {

	data, err := json.MarshalIndent(
		value,
		"",
		"  ",
	)

	if err != nil {
		return err
	}

	return os.WriteFile(
		path,
		data,
		0644,
	)
}
