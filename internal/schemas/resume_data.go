package schemas

var ResumeDataSchema = map[string]interface{}{
	"type": "object",
	"properties": map[string]interface{}{
		"education": map[string]interface{}{
			"type": "array",
			"items": map[string]interface{}{
				"type": "string",
			},
		},
		"experience": map[string]interface{}{
			"type": "array",
			"items": map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"title": map[string]interface{}{
						"type": "string",
					},
					"company": map[string]interface{}{
						"type": "string",
					},
					"duration": map[string]interface{}{
						"type": "string",
					},
					"description": map[string]interface{}{
						"type": "string",
					},
				},
				"required": []string{
					"title",
					"company",
					"duration",
					"description",
				},
			},
		},
		"skills": map[string]interface{}{
			"type": "array",
			"items": map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"skill": map[string]interface{}{
						"type": "string",
					},
					"evidence": map[string]interface{}{
						"type": "string",
					},
				},
				"required": []string{
					"skill",
					"evidence",
				},
			},
		},
		"projects": map[string]interface{}{
			"type": "array",
			"items": map[string]interface{}{
				"type": "string",
			},
		},
		"technologies": map[string]interface{}{
			"type": "array",
			"items": map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"technology": map[string]interface{}{
						"type": "string",
					},
					"evidence": map[string]interface{}{
						"type": "string",
					},
				},
				"required": []string{
					"technology",
					"evidence",
				},
			},
		},
		"soft_skills": map[string]interface{}{
			"type": "array",
			"items": map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"skill": map[string]interface{}{
						"type": "string",
					},
					"evidence": map[string]interface{}{
						"type": "string",
					},
				},
				"required": []string{
					"skill",
					"evidence",
				},
			},
		},
	},
	"required": []string{
		"education",
		"experience",
		"skills",
		"projects",
		"technologies",
		"soft_skills",
	},
}
