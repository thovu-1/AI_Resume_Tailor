package main

import (
	"AI_Resume_Tailor/internal/files"
	"AI_Resume_Tailor/internal/pipeline"
	"fmt"
	"log"
)

// To start, make sure ollama is hosting the model locally, you can do this by running `ollama serve` in your terminal.
// This will host the model locally and allow us to make requests to it. For this project, we are using the `resume-scrubber` model,
// which is a fine-tuned version of a large language model that is optimized for analyzing job postings and resumes.
// The work flow goes Resume + Job Posting
// Analysis -> Extract Resume data and extract Job Posting data
// Match -> Compare the data extracted from the resume and the job posting and determine which skills are a match, which are gaps, and extract evidence from the resume as to why a skill is a match.
// Tailor -> Take all of the data from the analysis and match steps and use it to rewrite the resume in a way that highlights the matched skills and minimizes the gaps.
func main() {

	resume, loadResumeErr := files.LoadResume("../samples/resume.txt")

	if loadResumeErr != nil {
		log.Fatal(loadResumeErr)
	}

	jobPosting, loadJobPostingErr := files.LoadText("../samples/posting.txt")

	if loadJobPostingErr != nil {
		log.Fatal(loadJobPostingErr)
	}

	// At this point we have successfully loaded both the resume and the job posting, so we can proceed with the analysis and tailoring.
	result, err := pipeline.Execute(resume, jobPosting)

	if err != nil {
		log.Fatal(err)
	}

	// This part is more for demonstration and debugging purposes
	// Loop through and print out the skills and evidence as to why it was matched.
	// This is mainly used for fine tuning and debugging, but it also gives us a nice visual representation of the match.
	fmt.Println("\n=== SKILL MATCHES ===")
	fmt.Println(result.Match.SkilledMatchesToString())

	var gaps = result.Match.GetGaps()

	if len(gaps) > 0 {
		fmt.Println()
		fmt.Println("=== SKILL GAPS ===")
		for _, gap := range gaps {
			fmt.Println(gap)
		}
	} else {
		fmt.Println("No skill gaps found! This resume is a great match for the job posting.")
	}
	// Putting a pause on generating resume for now, as the model is not screening the data reliablely.
	// fmt.Println("Generating tailored resume...")

	// rewritePrompt :=
	// 	prompts.RewriteResumePrompt(
	// 		resume,
	// 		analysis,
	// 		match,
	// 	)

	// tailoredResume, err :=
	// 	ollama.Generate(
	// 		rewritePrompt,
	// 	)

	// if err != nil {
	// 	log.Fatal(err)
	// }

	// err = files.SaveMarkdown(
	// 	"outputs/tailored_resume.md",
	// 	tailoredResume,
	// )

	// if err != nil {
	// 	log.Fatal(err)
	// }

	// fmt.Println()
	// fmt.Println("=== RESUME PREVIEW ===")
	// fmt.Println()

	// preview := tailoredResume

	// if len(preview) > 1000 {
	// 	preview = preview[:1000]
	// }

	// fmt.Println(preview)
}
