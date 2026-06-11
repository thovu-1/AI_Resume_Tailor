package services

import (
	"AI_Resume_Tailor/internal/helpers"
	"AI_Resume_Tailor/internal/models"
	"AI_Resume_Tailor/internal/prompts"
	"AI_Resume_Tailor/internal/schemas"
)

func GenerateResumeAnalysis(
	resume models.Resume,
) (models.ResumeData, error) {

	prompt := prompts.AnalyzeResumePrompt(
		resume,
	)

	response, err := helpers.GenerateJSONFromStructured[models.ResumeData](prompt, schemas.ResumeDataSchema)

	if err != nil {
		return models.ResumeData{}, err
	}

	return response, nil
}
