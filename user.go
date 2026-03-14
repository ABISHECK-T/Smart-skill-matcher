package main

import (
	"fmt"
	"math/rand"
)

type User struct {
	ID       string `json:"id"`
	Email    string `json:"email"`
	UserType string `json:"user_type"`
}

type StudentUser struct {
	User
	Name     string   `json:"name"`
	District string   `json:"district"`
	Skills   []string `json:"skills"`
	CGPA     float64  `json:"cgpa"`
}

type InternshipPosterUser struct {
	User
	CompanyName string `json:"company_name"`
	ContactName string `json:"contact_name"`
	District    string `json:"district"`
}

type Session struct {
	SessionID string
	UserID    string
	Email     string
	UserType  string
}

var sessions map[string]*Session
var studentUsers map[string]*StudentUser
var posterUsers map[string]*InternshipPosterUser

func init() {
	sessions = make(map[string]*Session)
	studentUsers = make(map[string]*StudentUser)
	posterUsers = make(map[string]*InternshipPosterUser)
}

func generateID() string {
	return fmt.Sprintf("ID_%d", rand.Intn(1000000))
}

func generateSessionID() string {
	return fmt.Sprintf("SESSION_%d", rand.Intn(9999999))
}

func StudentSignup(email, name, district string, skills []string, cgpa float64) (*Session, error) {
	if email == "" || name == "" {
		return nil, fmt.Errorf("email and name are required")
	}

	for _, user := range studentUsers {
		if user.Email == email {
			return nil, fmt.Errorf("student with this email already exists")
		}
	}

	userID := generateID()
	sessionID := generateSessionID()

	student := &StudentUser{
		User: User{
			ID:       userID,
			Email:    email,
			UserType: "student",
		},
		Name:     name,
		District: district,
		Skills:   skills,
		CGPA:     cgpa,
	}

	studentUsers[userID] = student

	session := &Session{
		SessionID: sessionID,
		UserID:    userID,
		Email:     email,
		UserType:  "student",
	}

	sessions[sessionID] = session
	return session, nil
}

func StudentLogin(email string) (*Session, error) {
	for _, user := range studentUsers {
		if user.Email == email {
			sessionID := generateSessionID()
			session := &Session{
				SessionID: sessionID,
				UserID:    user.ID,
				Email:     email,
				UserType:  "student",
			}
			sessions[sessionID] = session
			return session, nil
		}
	}
	return nil, fmt.Errorf("student not found with this email")
}

func PosterSignup(email, companyName, contactName, district string) (*Session, error) {
	if email == "" || companyName == "" {
		return nil, fmt.Errorf("email and company name are required")
	}

	for _, user := range posterUsers {
		if user.Email == email {
			return nil, fmt.Errorf("poster with this email already exists")
		}
	}

	userID := generateID()
	sessionID := generateSessionID()

	poster := &InternshipPosterUser{
		User: User{
			ID:       userID,
			Email:    email,
			UserType: "poster",
		},
		CompanyName: companyName,
		ContactName: contactName,
		District:    district,
	}

	posterUsers[userID] = poster

	session := &Session{
		SessionID: sessionID,
		UserID:    userID,
		Email:     email,
		UserType:  "poster",
	}

	sessions[sessionID] = session
	return session, nil
}

func PosterLogin(email string) (*Session, error) {
	for _, user := range posterUsers {
		if user.Email == email {
			sessionID := generateSessionID()
			session := &Session{
				SessionID: sessionID,
				UserID:    user.ID,
				Email:     email,
				UserType:  "poster",
			}
			sessions[sessionID] = session
			return session, nil
		}
	}
	return nil, fmt.Errorf("poster not found with this email")
}

func GetSession(sessionID string) *Session {
	return sessions[sessionID]
}

func GetStudentByID(userID string) *StudentUser {
	return studentUsers[userID]
}

func GetPosterByID(userID string) *InternshipPosterUser {
	return posterUsers[userID]
}

func GetStudentByEmail(email string) *StudentUser {
	for _, user := range studentUsers {
		if user.Email == email {
			return user
		}
	}
	return nil
}

func GetAllStudentUsers() []*StudentUser {
	var result []*StudentUser
	for _, user := range studentUsers {
		result = append(result, user)
	}
	return result
}
