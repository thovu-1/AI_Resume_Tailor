package helpers

import (
	"AI_Resume_Tailor/internal/files"
	"AI_Resume_Tailor/internal/ollama"
	"encoding/json"
	"log"
)

// This function generates a JSON response from a prompt and schema structure.
// It uses the ollama package to generate the response and then unmarshals it into the desired type.
func GenerateJSONFromStructured[T any](
	prompt string,
	schema interface{},
) (T, error) {
	var result T

	responseBytes, err := ollama.GenerateStructured(
		prompt,
		schema,
	)

	if err != nil {
		return result, err
	}

	if err := json.Unmarshal(responseBytes, &result); err != nil {
		return result, err
	}

	return result, nil
}

func SaveJSON(
	path string,
	data interface{},
) {
	err := files.SaveJSON(path, data)

	if err != nil {
		log.Fatal(err)
	}
}

// func GenerateResumeMatch(...) (models.ResumeMatch, error)
// {
// 	for i := 0; i < 3; i++ {

// 		match, err := generate()

// 		if err == nil &&
// 			match.Validate() == nil {

// 			return match, nil
// 		}
// 	}

// 	return models.ResumeMatch{}, errors.New(
// 		"failed after 3 attempts",
// 	)
// }
