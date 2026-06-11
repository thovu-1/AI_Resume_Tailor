package models

import (
	"encoding/json"
	"errors"
	"fmt"
)

type SkillMatch struct {
	Skill    string `json:"skill"`
	Matched  bool   `json:"matched"`
	Evidence string `json:"evidence"`
}

type ResumeMatch struct {
	SkillMatches       []SkillMatch `json:"skill_matches"`
	RelevantExperience []string     `json:"relevant_experience"`
	RelevantProjects   []string     `json:"relevant_projects"`
	ATSKeywords        []string     `json:"ats_keywords"`
}

func (m ResumeMatch) Validate() error {

	if m.RelevantExperience == nil {
		return errors.New("relevant_experience missing")
	}

	if m.RelevantProjects == nil {
		return errors.New("relevant_projects missing")
	}

	if m.SkillMatches == nil {
		return errors.New("skill_matches missing")
	}

	if m.ATSKeywords == nil {
		return errors.New("ats_keywords missing")
	}

	return nil
}

func (m ResumeMatch) ToString() string {
	prettyMatch, _ := json.MarshalIndent(m, "", "  ")

	return string(prettyMatch)
}

func (m ResumeMatch) SkilledMatchesToString() string {
	var result string

	for _, skill := range m.SkillMatches {

		if skill.Matched && skill.Evidence != "" {
			result += (fmt.Sprintf("%s -> %t\n", skill.Skill, skill.Matched))
			result += (fmt.Sprintf("Evidence: %s\n\n", skill.Evidence))
		}
	}

	return result
}

func (m ResumeMatch) GetGaps() []string {
	var gaps []string

	for _, skill := range m.SkillMatches {

		if !skill.Matched {
			gaps = append(gaps, fmt.Sprintf("- %s", skill.Skill))
		}
	}

	return gaps
}
