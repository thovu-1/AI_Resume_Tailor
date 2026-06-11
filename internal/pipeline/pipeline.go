package pipeline

import (
	"AI_Resume_Tailor/internal/helpers"
	"AI_Resume_Tailor/internal/models"
	"AI_Resume_Tailor/internal/services"
	"fmt"
	"log"
	"time"
)

type Result struct {
	Analysis models.JobAnalysis
	Match    models.ResumeMatch
	Resume   models.ResumeData
}

func Execute(
	resume models.Resume,
	posting string,
) (*Result, error) {
	// Starting a time tracker to see how long it takes to run the job analysis, we want to optimize it as much as possible.
	start := time.Now()
	// -----------------------------Resume Analysis starts here---------------------------------
	fmt.Println("Running Resume Analysis...")
	resumeData, err := services.GenerateResumeAnalysis(resume)

	fmt.Printf("Resume Analysis took: %v\n", time.Since(start))

	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("\n=== RESUME ANALYSIS ===")

	// Save the Resume Analysis to a JSON file for review.
	helpers.SaveJSON("../outputs/resume_analysis.json", resumeData)

	fmt.Println(resumeData.ToString())

	// -----------------------------Job Analysis starts here---------------------------------
	fmt.Println("Running Job Analysis...")
	analysis, err := services.GenerateJobAnalysis(posting)

	fmt.Printf("Job Analysis took: %v\n", time.Since(start))

	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("\n=== JOB ANALYSIS ===")

	// Save the analysis to a JSON file for review.
	helpers.SaveJSON("../outputs/job_analysis.json", analysis)

	fmt.Println(analysis.ToString())

	// -----------------------------Resume Matching starts here---------------------------------
	fmt.Println("\nRunning Resume Match...")
	match, err := services.GenerateResumeMatch(resumeData, analysis)

	fmt.Printf("Resume Match took: %v\n", time.Since(start))

	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("\n=== RESUME MATCH ===")

	helpers.SaveJSON("../outputs/resume_match.json", match)

	fmt.Println(match.ToString())

	return &Result{
		Analysis: analysis,
		Match:    match,
		Resume:   resumeData,
	}, nil
}
