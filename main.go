package main

import (
	"fmt"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"net/http"
)

var internships []Internship
var studentInternships map[string][]Internship

func init() {
	studentInternships = make(map[string][]Internship)
}

func main() {
	router := gin.Default()

	router.Use(cors.Default())

	router.Static("/static", "./static")

	router.GET("/", func(c *gin.Context) {
		c.File("./static/index.html")
	})

	router.GET("/student-dashboard", func(c *gin.Context) {
		c.File("./static/student-dashboard.html")
	})

	router.GET("/poster-dashboard", func(c *gin.Context) {
		c.File("./static/poster-dashboard.html")
	})

	router.GET("/ping", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "pong",
		})
	})

	router.POST("/api/student-signup", StudentSignupHandler)
	router.POST("/api/student-login", StudentLoginHandler)
	router.POST("/api/poster-signup", PosterSignupHandler)
	router.POST("/api/poster-login", PosterLoginHandler)

	router.POST("/api/add-skills", AddSkillsHandler)
	router.GET("/api/student-profile", GetStudentProfileHandler)
	router.GET("/api/match-internships", MatchInternshipsHandler)

	router.POST("/api/add-internship", AddInternshipHandler)
	router.GET("/api/poster-internships", GetPosterInternshipsHandler)
	router.GET("/api/all-internships", GetAllInternshipsHandler)

	router.GET("/api/students", GetAllStudentsHandler)

	fmt.Println("Server started at http://localhost:9092")
	router.Run(":9092")
}

func StudentSignupHandler(c *gin.Context) {
	var req struct {
		Email    string  `json:"email"`
		Name     string  `json:"name"`
		District string  `json:"district"`
		CGPA     float64 `json:"cgpa"`
	}

	if err := c.BindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request data"})
		return
	}

	session, err := StudentSignup(req.Email, req.Name, req.District, []string{}, req.CGPA)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message":    "Student signup successful",
		"session_id": session.SessionID,
		"user_id":    session.UserID,
		"email":      session.Email,
	})
}

func StudentLoginHandler(c *gin.Context) {
	var req struct {
		Email string `json:"email"`
	}

	if err := c.BindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request data"})
		return
	}

	session, err := StudentLogin(req.Email)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":    "Student login successful",
		"session_id": session.SessionID,
		"user_id":    session.UserID,
		"email":      session.Email,
	})
}

func PosterSignupHandler(c *gin.Context) {
	var req struct {
		Email       string `json:"email"`
		CompanyName string `json:"company_name"`
		ContactName string `json:"contact_name"`
		District    string `json:"district"`
	}

	if err := c.BindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request data"})
		return
	}

	session, err := PosterSignup(req.Email, req.CompanyName, req.ContactName, req.District)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message":    "Poster signup successful",
		"session_id": session.SessionID,
		"user_id":    session.UserID,
		"email":      session.Email,
	})
}

func PosterLoginHandler(c *gin.Context) {
	var req struct {
		Email string `json:"email"`
	}

	if err := c.BindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request data"})
		return
	}

	session, err := PosterLogin(req.Email)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":    "Poster login successful",
		"session_id": session.SessionID,
		"user_id":    session.UserID,
		"email":      session.Email,
	})
}

func AddSkillsHandler(c *gin.Context) {
	var req struct {
		SessionID string   `json:"session_id"`
		Skills    []string `json:"skills"`
	}

	if err := c.BindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request data"})
		return
	}

	session := GetSession(req.SessionID)
	if session == nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid session"})
		return
	}

	student := GetStudentByID(session.UserID)
	if student == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Student not found"})
		return
	}

	student.Skills = req.Skills
	c.JSON(http.StatusOK, gin.H{
		"message": "Skills added successfully",
		"skills":  student.Skills,
	})
}

func GetStudentProfileHandler(c *gin.Context) {
	sessionID := c.Query("session_id")
	if sessionID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "session_id required"})
		return
	}

	session := GetSession(sessionID)
	if session == nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid session"})
		return
	}

	student := GetStudentByID(session.UserID)
	if student == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Student not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"student": student,
	})
}

func MatchInternshipsHandler(c *gin.Context) {
	sessionID := c.Query("session_id")
	if sessionID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "session_id required"})
		return
	}

	session := GetSession(sessionID)
	if session == nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid session"})
		return
	}

	student := GetStudentByID(session.UserID)
	if student == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Student not found"})
		return
	}

	var matches []MatchResultWithStudentUser
	for _, internship := range internships {
		matchScore := CalculateMatchScoreForStudent(student, &internship)
		if matchScore > 0 {
			matches = append(matches, MatchResultWithStudentUser{
				Internship: internship,
				MatchScore: matchScore,
			})
		}
	}

	SortMatches(ConvertToMatchResults(matches))

	c.JSON(http.StatusOK, gin.H{
		"student": student,
		"matches": matches,
	})
}

func AddInternshipHandler(c *gin.Context) {
	var req struct {
		SessionID      string   `json:"session_id"`
		RoleTitle      string   `json:"role_title"`
		RequiredSkills []string `json:"required_skills"`
		MinimumCGPA    float64  `json:"minimum_cgpa"`
		Stipend        float64  `json:"stipend"`
	}

	if err := c.BindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request data"})
		return
	}

	session := GetSession(req.SessionID)
	if session == nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid session"})
		return
	}

	poster := GetPosterByID(session.UserID)
	if poster == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Poster not found"})
		return
	}

	internship := Internship{
		CompanyName:    poster.CompanyName,
		RoleTitle:      req.RoleTitle,
		RequiredSkills: req.RequiredSkills,
		MinimumCGPA:    req.MinimumCGPA,
		District:       poster.District,
		Stipend:        req.Stipend,
		PostedBy:       session.UserID,
	}

	internships = append(internships, internship)

	c.JSON(http.StatusCreated, gin.H{
		"message":     "Internship added successfully",
		"internship":  internship,
	})
}

func GetPosterInternshipsHandler(c *gin.Context) {
	sessionID := c.Query("session_id")
	if sessionID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "session_id required"})
		return
	}

	session := GetSession(sessionID)
	if session == nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid session"})
		return
	}

	var posterInternships []Internship
	for _, internship := range internships {
		if internship.PostedBy == session.UserID {
			posterInternships = append(posterInternships, internship)
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"internships": posterInternships,
	})
}

func GetAllInternshipsHandler(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"internships": internships,
	})
}

func GetAllStudentsHandler(c *gin.Context) {
	students := GetAllStudentUsers()
	c.JSON(http.StatusOK, gin.H{
		"students": students,
	})
}
