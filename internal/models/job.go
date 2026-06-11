package models

import (
	"encoding/json"
	"errors"
)

type JobAnalysis struct {
	RequiredSkills         []string `json:"required_skills"`
	PreferredSkills        []string `json:"preferred_skills"`
	Technologies           []string `json:"technologies"`
	SoftSkills             []string `json:"soft_skills"`
	ExperienceRequirements []string `json:"experience_requirements"`
}

func (j JobAnalysis) Validate() error {

	if len(j.RequiredSkills) == 0 {
		return errors.New(
			"required_skills is empty",
		)
	}

	if len(j.Technologies) == 0 {
		return errors.New(
			"technologies is empty",
		)
	}

	return nil
}

func (j JobAnalysis) ToString() string {
	prettyAnalysis, _ := json.MarshalIndent(j, "", "  ")

	return string(prettyAnalysis)
}
