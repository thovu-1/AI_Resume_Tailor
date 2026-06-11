package prompts

import (
	"AI_Resume_Tailor/internal/models"
	"fmt"
)

func AnalyzeResumePrompt(resume models.Resume) string {
	return fmt.Sprintf(`
You are an expert career coach and resume writer.
Your task is to analyze the following resume and extract the
Experience, Skills, Technologies, and Soft Skills of this resume.

Analyze this resume meticulously.

Follow this format for your analysis and return ONLY valid JSON.

Example:

{
  "Education": []
  "Experience": [
    {
      "Title": "Software Developer",
      "Company": "Some company",
      "Duration": "2018 - 2020",
    }
  ],
  "Skills": [
    {
      "Skill": "Go",
      "Evidence": "Built and maintained backend services utilizing Go."
    }
  ],
  "Projects": [
    "Built a SaaS application that allowed users to track their fitness goals."
  ],
  "Technologies": [
    {
      "Technology": "Docker",
      "Evidence": "Containerized applications for deployment."
    }
  ],
  "SoftSkills": [
    {
      "SoftSkill": "Communication",
      "Evidence": "Effectively communicated with cross-functional teams."
    }
  ]
}

Tips: 
- Focus on extracting explicit information. Do not infer or assume any information that is not directly stated in the resume.
- For skills and technologies, look for specific mentions in the resume. If a skill or technology is mentioned, provide the exact evidence from the resume that supports it.
- For experience, extract the job title, company name, and duration of each position listed in the resume.
- For education, extract the degree, field of study, and institution for each educational experience listed in the resume.
- For soft skills, look for specific mentions of soft skills in the resume and provide the evidence that supports it.
- For projects, extract any specific projects mentioned in the resume and provide a brief description of each project.

Return ONLY valid JSON.

RESUME:

%s
`, resume.Content)
}
