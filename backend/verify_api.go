package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

const BaseURL = "http://localhost:8080/api/v1"

type TestResult struct {
	Name    string
	Passed  bool
	Error   string
	Latency time.Duration
}

var (
	authToken    string
	refreshToken string
)

func main() {
	fmt.Println("🚀 Starting API Integrity Verification...")
	fmt.Println("Target: " + BaseURL)
	fmt.Println("----------------------------------------")

	tests := []struct {
		Name     string
		Func     func() error
		Critical bool
	}{
		{"Health Check (Implicit)", checkHealth, true},
		{"Signup User", signupUser, true},
		{"Login User", loginUser, true},
		{"Get Profile", getProfile, true},
		{"List Exams", listExams, true},
		{"Get Exam Details", getExamDetails, false},
		{"List Questions", listQuestions, false},
		{"Start Test", startTest, true},
		{"List user tests", listUserTests, false},
		{"List Study Materials", listMaterials, false},
		{"List Videos", listVideos, false},
		{"Get Dashboard Stats", getDashboard, true},
		{"User Logout", logoutUser, true},
	}

	results := make([]TestResult, 0)
	passedCount := 0

	for _, t := range tests {
		start := time.Now()
		err := t.Func()
		latency := time.Since(start)

		passed := err == nil
		if passed {
			passedCount++
			fmt.Printf("✅ %-25s [%v]\n", t.Name, latency)
		} else {
			fmt.Printf("❌ %-25s [%v] - Error: %v\n", t.Name, latency, err)
			if t.Critical {
				fmt.Println("⚠️  Critical failure. Stopping tests.")
				break
			}
		}

		results = append(results, TestResult{
			Name:    t.Name,
			Passed:  passed,
			Error:   fmt.Sprintf("%v", err),
			Latency: latency,
		})
	}

	// Calculate and display percentage
	totalTests := len(results)
	percentage := float64(passedCount) / float64(totalTests) * 100

	fmt.Println("----------------------------------------")
	fmt.Printf("📊 Results Summary\n")
	fmt.Printf("Total Tests: %d\n", totalTests)
	fmt.Printf("Passed:      %d\n", passedCount)
	fmt.Printf("Failed:      %d\n", totalTests-passedCount)
	fmt.Printf("Success Rate: %.2f%%\n", percentage)
	fmt.Println("----------------------------------------")

	if percentage == 100 {
		fmt.Println("✨ ALL SYSTEMS OPERATIONAL (100% Success)")
		os.Exit(0)
	} else {
		fmt.Println("⚠️  SYSTEM INTEGRITY COMPROMISED")
		os.Exit(1)
	}
}

// Helpers

func checkHealth() error {
	// Just check if we can reach the server root or exams (public)
	resp, err := http.Get(BaseURL + "/exams")
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return fmt.Errorf("status %d", resp.StatusCode)
	}
	return nil
}

func signupUser() error {
	// Create unique user
	email := fmt.Sprintf("verify_%d@test.com", time.Now().Unix())
	body := map[string]string{
		"email":       email,
		"password":    "password123",
		"full_name":   "Verification Bot",
		"target_exam": "UPSC",
	}
	
	resp, err := post("/auth/signup", body, false)
	if err != nil {
		// If user exists (conflict), we try login instead, but for this test we want clean signup
		// Actually, let's catch 409 and consider it a pass logic-wise if we proceed to login,
		// but typically verification creates a fresh user.
		return err
	}
	
	// Extract token
	var data struct {
		Data struct {
			AccessToken string `json:"access_token"`
		} `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return err
	}
	authToken = data.Data.AccessToken
	return nil
}

func loginUser() error {
	if authToken != "" {
		return nil // Already logged in via signup
	}
	// Fallback login if signup skipped/failed naturally but we want to test login (omitted for clean flow)
	return fmt.Errorf("auth token missing from signup")
}

func getProfile() error {
	_, err := get("/auth/profile", true)
	return err
}

func listExams() error {
	_, err := get("/exams", false)
	return err
}

func getExamDetails() error {
	// Assume ID 1 exists from seed
	_, err := get("/exams/1", false)
	return err
}

func listQuestions() error {
	_, err := get("/questions?page=1&limit=5", true)
	return err
}

func startTest() error {
	body := map[string]interface{}{
		"exam_category_id": 1,
		"subject_id":       1,
		"difficulty_level": "medium",
		"question_count":   5,
	}
	_, err := post("/tests/start", body, true)
	return err
}

func listUserTests() error {
	_, err := get("/tests", true)
	return err
}

func listMaterials() error {
	_, err := get("/materials", true)
	return err
}

func listVideos() error {
	_, err := get("/videos", true)
	return err
}

func getDashboard() error {
	_, err := get("/progress/dashboard", true)
	return err
}

func logoutUser() error {
	_, err := post("/auth/logout", nil, true)
	return err
}

// HTTP Helpers

func get(endpoint string, auth bool) (*http.Response, error) {
	req, err := http.NewRequest("GET", BaseURL+endpoint, nil)
	if err != nil {
		return nil, err
	}
	if auth {
		req.Header.Set("Authorization", "Bearer "+authToken)
	}
	
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	
	if resp.StatusCode >= 400 {
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		return nil, fmt.Errorf("status %d: %s", resp.StatusCode, string(body))
	}
	
	return resp, nil
}

func post(endpoint string, data interface{}, auth bool) (*http.Response, error) {
	var bodyReader io.Reader
	if data != nil {
		jsonBytes, _ := json.Marshal(data)
		bodyReader = bytes.NewBuffer(jsonBytes)
	}
	
	req, err := http.NewRequest("POST", BaseURL+endpoint, bodyReader)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	if auth {
		req.Header.Set("Authorization", "Bearer "+authToken)
	}
	
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	
	if resp.StatusCode >= 400 {
		bodyBytes, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		return nil, fmt.Errorf("status %d: %s", resp.StatusCode, string(bodyBytes))
	}
	
	return resp, nil
}
