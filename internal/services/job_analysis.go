package services

import (
	"AI_Resume_Tailor/internal/helpers"
	"AI_Resume_Tailor/internal/models"
	"AI_Resume_Tailor/internal/prompts"
	"AI_Resume_Tailor/internal/schemas"
)

func GenerateJobAnalysis(
	jobPosting string,
) (models.JobAnalysis, error) {

	prompt := prompts.AnalyzeJobPrompt(
		jobPosting,
	)

	response, err := helpers.GenerateJSONFromStructured[models.JobAnalysis](prompt, schemas.JobAnalysisSchema)

	if err != nil {
		return models.JobAnalysis{}, err
	}

	return response, nil
}
