package main

import (
	"sort"
	"strings"
)

type Internship struct {
	CompanyName    string   `json:"company_name"`
	RoleTitle      string   `json:"role_title"`
	RequiredSkills []string `json:"required_skills"`
	MinimumCGPA    float64  `json:"minimum_cgpa"`
	District       string   `json:"district"`
	Stipend        float64  `json:"stipend"`
	PostedBy       string   `json:"posted_by"`
}

type MatchResult struct {
	Internship Internship `json:"internship"`
	MatchScore float64    `json:"match_score"`
}

type MatchResultWithStudentUser struct {
	Internship Internship `json:"internship"`
	MatchScore float64    `json:"match_score"`
}

// CalculateMatchScore calculates the match score between a student and an internship
// Score = (matched_skills / total_required_skills) * 100 + (20 if district matches)
func CalculateMatchScore(student *Student, internship *Internship) float64 {
	// Check CGPA eligibility
	if student.CGPA < internship.MinimumCGPA {
		return 0
	}

	// Count matched skills (case-insensitive)
	matchedSkills := 0
	for _, requiredSkill := range internship.RequiredSkills {
		for _, studentSkill := range student.Skills {
			// Convert to lowercase for case-insensitive comparison
			if strings.ToLower(strings.TrimSpace(requiredSkill)) == strings.ToLower(strings.TrimSpace(studentSkill)) {
				matchedSkills++
				break
			}
		}
	}

	// Calculate base match score as percentage
	skillMatchPercentage := (float64(matchedSkills) / float64(len(internship.RequiredSkills))) * 100

	// Add bonus if district matches
	if strings.ToLower(student.District) == strings.ToLower(internship.District) {
		skillMatchPercentage += 20
	}

	// Cap the score at 100
	if skillMatchPercentage > 100 {
		skillMatchPercentage = 100
	}

	return skillMatchPercentage
}

func SortMatches(matches []MatchResult) {
	sort.Slice(matches, func(i, j int) bool {
		return matches[i].MatchScore > matches[j].MatchScore
	})
}

func CalculateMatchScoreForStudent(student *StudentUser, internship *Internship) float64 {
	if student.CGPA < internship.MinimumCGPA {
		return 0
	}

	matchedSkills := 0
	for _, requiredSkill := range internship.RequiredSkills {
		for _, studentSkill := range student.Skills {
			if strings.ToLower(strings.TrimSpace(requiredSkill)) == strings.ToLower(strings.TrimSpace(studentSkill)) {
				matchedSkills++
				break
			}
		}
	}

	skillMatchPercentage := (float64(matchedSkills) / float64(len(internship.RequiredSkills))) * 100

	if strings.ToLower(student.District) == strings.ToLower(internship.District) {
		skillMatchPercentage += 20
	}

	if skillMatchPercentage > 100 {
		skillMatchPercentage = 100
	}

	return skillMatchPercentage
}

func ConvertToMatchResults(matches []MatchResultWithStudentUser) []MatchResult {
	var result []MatchResult
	for _, m := range matches {
		result = append(result, MatchResult{
			Internship: m.Internship,
			MatchScore: m.MatchScore,
		})
	}
	return result
}
