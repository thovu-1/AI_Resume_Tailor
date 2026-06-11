package schemas

var JobAnalysisSchema = map[string]interface{}{
	"type": "object",
	"properties": map[string]interface{}{
		"required_skills": map[string]interface{}{
			"type": "array",
			"items": map[string]interface{}{
				"type": "string",
			},
		},
		"preferred_skills": map[string]interface{}{
			"type": "array",
			"items": map[string]interface{}{
				"type": "string",
			},
		},
		"technologies": map[string]interface{}{
			"type": "array",
			"items": map[string]interface{}{
				"type": "string",
			},
		},
		"soft_skills": map[string]interface{}{
			"type": "array",
			"items": map[string]interface{}{
				"type": "string",
			},
		},
		"experience_requirements": map[string]interface{}{
			"type": "array",
			"items": map[string]interface{}{
				"type": "string",
			},
		},
	},
	"required": []string{
		"required_skills",
		"preferred_skills",
		"technologies",
		"soft_skills",
		"experience_requirements",
	},
}
