package prompts

import (
	"encoding/json"
	"fmt"

	"AI_Resume_Tailor/internal/models"
)

func MatchResumePrompt(
	resume models.ResumeData,
	job models.JobAnalysis,
) string {

	resumeJSON, _ := json.MarshalIndent(
		resume,
		"",
		"  ",
	)

	jobJSON, _ := json.MarshalIndent(
		job,
		"",
		"  ",
	)

	return fmt.Sprintf(`
You are an expert technical recruiter.

Analyze the resume against the job requirements.

For EACH required skill and preferred skill:

1. Search the resume for direct evidence.
2. Do not infer skills.
3. Do not infer experience.
4. Do not use related technologies as evidence.
5. Provide supporting evidence directly from the resume.
6. If the skill is explicitly mentioned, matched=true.
7. If the skill is not explicitly mentioned, matched=false.
8. If matched=false, evidence should be an empty string.
9. If multiple pieces of evidence exist, select the strongest and most direct evidence.

Return JSON ONLY.

Example:

{
  "skill_matches": [
    {
      "skill": "PostgreSQL",
      "matched": true,
      "evidence": "Built and maintained SaaS features utilizing PostgreSQL."
    }
  ],
  "relevant_experience": [],
  "relevant_projects": [],
  "ats_keywords": []
}

JOB REQUIREMENTS:

%s

RESUME:

%s
`,
		string(jobJSON),
		string(resumeJSON),
	)
}
