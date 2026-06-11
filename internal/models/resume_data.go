package models

import "encoding/json"

type Experience struct {
	Title    string `json:"title"`
	Company  string `json:"company"`
	Duration string `json:"duration"`
}
type Skills struct {
	Skill    string `json:"skill"`
	Evidence string `json:"evidence"`
}

type Technologies struct {
	Technology string `json:"technology"`
	Evidence   string `json:"evidence"`
}

type SoftSkills struct {
	SoftSkill string `json:"soft_skill"`
	Evidence  string `json:"evidence"`
}

type ResumeData struct {
	Education    []string       `json:"education"`
	Experience   []Experience   `json:"experience"`
	Skills       []Skills       `json:"skills"`
	Projects     []string       `json:"projects"`
	Technologies []Technologies `json:"technologies"`
	SoftSkills   []SoftSkills   `json:"soft_skills"`
	ATSKeywords  []string       `json:"ats_keywords"`
}

func (r ResumeData) ToString() string {
	prettyAnalysis, _ := json.MarshalIndent(r, "", "  ")

	return string(prettyAnalysis)
}
