package prompts

import (
	"AI_Resume_Tailor/internal/models"
	"fmt"
)

func AnalyzeResumePrompt(resume models.Resume) string {
	return fmt.Sprintf(`
Analyze this resume.

Return ONLY valid JSON.

{
  "required_skills": [],
  "preferred_skills": [],
  "technologies": [],
  "soft_skills": []
}

RESUME:

%s
`, resume.Content)
}
