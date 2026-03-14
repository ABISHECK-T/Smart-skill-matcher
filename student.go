package main

// Student represents a student with their profile information
type Student struct {
	Name     string   `json:"name"`
	Email    string   `json:"email"`
	District string   `json:"district"`
	Skills   []string `json:"skills"`
	CGPA     float64  `json:"cgpa"`
}
