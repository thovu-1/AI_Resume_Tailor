package prompts

import (
	"encoding/json"
	"fmt"

	"AI_Resume_Tailor/internal/models"
)

func RewriteResumePrompt(
	resume models.ResumeData,
	job models.JobAnalysis,
	match models.ResumeMatch,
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

	matchJSON, _ := json.MarshalIndent(
		match,
		"",
		"  ",
	)

	return fmt.Sprintf(`
You are an expert technical recruiter and resume writer.

Your task is to tailor the resume to the job posting.

RULES:

- Never invent experience.
- Never invent technologies.
- Never invent certifications.
- Never invent employers.
- Never invent years of experience.
- Never invent accomplishments.
- Only use information present in the source resume.
- Prioritize the most relevant experience.
- Optimize for ATS keyword matching.
- Improve wording and clarity.

Output ONLY markdown.

JOB ANALYSIS:

%s

RESUME MATCH:

%s

SOURCE RESUME:

%s
`,
		string(jobJSON),
		string(matchJSON),
		string(resumeJSON),
	)
}
