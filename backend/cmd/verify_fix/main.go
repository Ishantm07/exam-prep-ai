package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"time"
)

const baseURL = "http://localhost:8080/api/v1"

func main() {
	email := fmt.Sprintf("verify_%d@example.com", time.Now().Unix())
	password := "password123"

	// 1. Register
	fmt.Println("1. Registering user:", email)
	registerPayload := map[string]string{
		"email":     email,
		"password":  password,
		"full_name": "Verification User",
	}
	jsonData, _ := json.Marshal(registerPayload)
	resp, err := http.Post(baseURL+"/auth/signup", "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		fmt.Println("Error registering:", err)
		return
	}
	resp.Body.Close()
	if resp.StatusCode != 201 && resp.StatusCode != 200 {
		fmt.Println("Registration failed status:", resp.StatusCode)
		// Proceed anyway, maybe user exists
	}

	// 2. Login
	fmt.Println("2. Logging in...")
	loginPayload := map[string]string{
		"email":    email,
		"password": password,
	}
	jsonData, _ = json.Marshal(loginPayload)
	resp, err = http.Post(baseURL+"/auth/login", "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		fmt.Println("Error logging in:", err)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		fmt.Println("Login failed status:", resp.StatusCode)
		return
	}

	var result map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&result)

	tokenData, ok := result["data"].(map[string]interface{})
	if !ok {
		fmt.Println("Login response format invalid")
		return
	}
	token := tokenData["token"].(string)
	fmt.Println("   Success! Token received.")

	// 3. List Materials
	fmt.Println("3. Fetching Materials (Exam='UPSC Civil Services', Subject='Economics', Diff='Intermediate')...")

	client := &http.Client{}
	req, _ := http.NewRequest("GET", baseURL+"/materials", nil)
	q := req.URL.Query()
	q.Add("exam_type", "UPSC Civil Services") // Testing Name matching
	q.Add("subject", "Economics")
	q.Add("difficulty", "Intermediate")
	req.URL.RawQuery = q.Encode()

	req.Header.Add("Authorization", "Bearer "+token)

	resp, err = client.Do(req)
	if err != nil {
		fmt.Println("Error fetching materials:", err)
		return
	}
	defer resp.Body.Close()

	body, _ := ioutil.ReadAll(resp.Body)
	fmt.Println("Response Status:", resp.Status)

	if resp.StatusCode == 200 {
		var matResult map[string]interface{}
		json.Unmarshal(body, &matResult)
		if materials, ok := matResult["data"].([]interface{}); ok {
			fmt.Printf("   Found %d materials!\n", len(materials))
			for _, m := range materials {
				mat := m.(map[string]interface{})
				fmt.Printf("   - %s (Diff: %s)\n", mat["title"], mat["difficulty_level"])
			}
		} else {
			fmt.Println("   No data field in response")
		}
	} else {
		fmt.Println("   Response Body:", string(body))
	}
}
