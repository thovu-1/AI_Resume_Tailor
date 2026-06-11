package models

import "encoding/json"

type ResumeData struct {
	Skills      []SkillMatch `json:"skill_matches"`
	Education   []string     `json:"relevant_experience"`
	Projects    []string     `json:"relevant_projects"`
	ATSKeywords []string     `json:"ats_keywords"`
}

func (r ResumeData) ToString() string {
	prettyAnalysis, _ := json.MarshalIndent(r, "", "  ")

	return string(prettyAnalysis)
}
