package prompts

import (
	"AI_Resume_Tailor/internal/models"
	"encoding/json"
	"fmt"
)

func MatchFinalizePrompt(
	resume models.ResumeData,
	job models.JobAnalysis,
) string {

	resumeJson, _ := json.MarshalIndent(
		resume,
		"",
		"  ",
	)

	jobJson, _ := json.MarshalIndent(
		job,
		"",
		"  ",
	)

	return fmt.Sprintf(`
Compare:

1. Original Resume
2. Generated Resume

Identify:

- invented technologies
- invented achievements
- exaggerated claims
- misleading wording

Return JSON.

Provide a risk score from 1-10.
Return ONLY JSON.

Original Resume:

%s

Generated Resume:

%s
`,
		string(jobJson),
		string(resumeJson),
	)
}
