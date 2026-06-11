package files

import (
	"os"

	"AI_Resume_Tailor/internal/models"
)

func LoadResume(path string) (models.Resume, error) {
	bytes, err := os.ReadFile(path)
	if err != nil {
		return models.Resume{}, err
	}

	return models.Resume{
		Content: string(bytes),
	}, nil
}

func LoadText(path string) (string, error) {
	bytes, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}

	return string(bytes), nil
}
