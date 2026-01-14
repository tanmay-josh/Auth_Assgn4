package main

import (
	"bufio"
	"encoding/base64"
	"fmt"
	"os"
	"strings"
	"time"
)

var users = map[string]string{
	"user@example.com":   "password123",
	"admin@example.com": "admin456",
}

var authCodes = make(map[string]string)

func main() {
	fmt.Println("\n=== Mock SSO Flow ===\n")

	// Step 1
	fmt.Println("Step 1: Redirect")
	fmt.Println("Redirecting to Identity Provider...")
	fmt.Println()

	// Step 2
	fmt.Println("Step 2: IdP Login")
	authCode := doLogin()
	if authCode == "" {
		fmt.Println("Login failed")
		return
	}

	// Step 3
	fmt.Println("\nStep 3: Token Exchange")
	fmt.Print("Enter auth code: ")
	reader := bufio.NewReader(os. Stdin)
	inputCode, _ := reader.ReadString('\n')
	inputCode = strings. TrimSpace(inputCode)
	
	tokens := exchangeToken(inputCode)
	if tokens == nil {
		fmt.Println("Token exchange failed")
		return
	}

	// Step 4
	fmt. Println("\nStep 4: Token Verification")
	verifyToken(tokens)
}

func doLogin() string {
	reader := bufio.NewReader(os.Stdin)
	
	fmt.Print("Username: ")
	username, _ := reader.ReadString('\n')
	username = strings.TrimSpace(username)

	fmt.Print("Password: ")
	password, _ := reader. ReadString('\n')
	password = strings.TrimSpace(password)

	if pass, ok := users[username]; ok && pass == password {
		fmt.Println("\nLogin OK")
		
		authCode := "XYZ123" + base64.StdEncoding. EncodeToString([]byte(username))[: 8]
		authCodes[authCode] = username
		
		fmt.Printf("Auth Code: %s\n", authCode)
		return authCode
	}

	fmt.Println("Invalid credentials")
	return ""
}

func exchangeToken(code string) map[string]string {
	username, exists := authCodes[code]
	if !exists {
		fmt. Println("Invalid auth code")
		return nil
	}

	delete(authCodes, code)

	header := base64.StdEncoding. EncodeToString([]byte(`{"alg":"RS256"}`))
	payload := base64.StdEncoding. EncodeToString([]byte(fmt.Sprintf(
		`{"sub":"%s","exp":%d,"iat":%d}`,
		username,
		time.Now().Add(1*time.Hour).Unix(),
		time.Now().Unix(),
	)))
	sig := base64.StdEncoding.EncodeToString([]byte("signature"))

	idToken := fmt.Sprintf("%s.%s.%s", header, payload, sig)
	accessToken := "xyz.access." + base64.StdEncoding. EncodeToString([]byte(username))

	tokens := map[string]string{
		"id_token":     idToken,
		"access_token": accessToken,
	}

	fmt.Printf("\n{ id_token: \"%s\", access_token: \"%s\" }\n", idToken, accessToken)
	
	return tokens
}

func verifyToken(tokens map[string]string) {
	idToken := tokens["id_token"]
	accessToken := tokens["access_token"]

	// Check not empty
	if idToken == "" || accessToken == "" {
		fmt.Println("Invalid Token:  empty")
		return
	}
	fmt. Println("✓ Tokens not empty")

	// Check structure
	parts := strings.Split(idToken, ".")
	if len(parts) != 3 {
		fmt.Println("Invalid Token: bad structure")
		return
	}
	fmt.Println("✓ Valid structure (3 parts)")

	// Check claims
	payloadBytes, err := base64.StdEncoding.DecodeString(parts[1])
	if err != nil {
		fmt.Println("Invalid Token: can't decode")
		return
	}

	payload := string(payloadBytes)
	requiredClaims := []string{"sub", "exp", "iat"}
	
	for _, claim := range requiredClaims {
		if !strings.Contains(payload, claim) {
			fmt.Printf("Invalid Token: missing %s\n", claim)
			return
		}
	}
	fmt.Println("✓ Contains expected claims")

	fmt.Println("\nToken Verified")
}