package schemas

var ResumeMatchSchema = map[string]interface{}{
	"type": "object",
	"properties": map[string]interface{}{
		"skill_matches": map[string]interface{}{
			"type": "array",
			"items": map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"skill": map[string]interface{}{
						"type": "string",
					},
					"matched": map[string]interface{}{
						"type": "boolean",
					},
					"evidence": map[string]interface{}{
						"type": "string",
					},
				},
				"required": []string{
					"skill",
					"matched",
					"evidence",
				},
			},
		},
		"relevant_experience": map[string]interface{}{
			"type": "array",
			"items": map[string]interface{}{
				"type": "string",
			},
		},
		"relevant_projects": map[string]interface{}{
			"type": "array",
			"items": map[string]interface{}{
				"type": "string",
			},
		},
		"ats_keywords": map[string]interface{}{
			"type": "array",
			"items": map[string]interface{}{
				"type": "string",
			},
		},
	},
	"required": []string{
		"skill_matches",
		"relevant_experience",
		"relevant_projects",
		"ats_keywords",
	},
}
