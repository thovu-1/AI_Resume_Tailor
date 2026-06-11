package prompts

import "fmt"

func AnalyzeJobPrompt(job string) string {
	return fmt.Sprintf(`
Analyze this job posting.

Return ONLY valid JSON.

{
  "required_skills": [],
  "preferred_skills": [],
  "technologies": [],
  "soft_skills": []
}

JOB POSTING:

%s
`, job)
}
