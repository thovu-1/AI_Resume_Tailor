package services

import (
	"log"

	"AI_Resume_Tailor/internal/helpers"
	"AI_Resume_Tailor/internal/models"
	"AI_Resume_Tailor/internal/prompts"
	"AI_Resume_Tailor/internal/schemas"
)

func GenerateResumeMatch(
	resume models.ResumeData,
	job models.JobAnalysis,
) (models.ResumeMatch, error) {

	prompt := prompts.MatchResumePrompt(
		resume,
		job,
	)

	response, err := helpers.GenerateJSONFromStructured[models.ResumeMatch](prompt, schemas.ResumeMatchSchema)

	if err != nil {
		return models.ResumeMatch{}, err
	}

	// Now validate the match using the schema, if it doesn't validate, return an error.
	// We want to return here because if the match doesn't validate,
	// it means the model didn't return the expected structure and we don't want to proceed with an invalid match.
	if err := response.Validate(); err != nil {
		log.Fatalf("invalid resume match: %v", err)
		return models.ResumeMatch{}, err
	}

	return response, nil
}
