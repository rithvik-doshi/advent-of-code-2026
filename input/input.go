package input

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"time"
)

func getUrlTemplate(year int, day int) string {
	return fmt.Sprintf("https://adventofcode.com/%s/day/%s/input", strconv.Itoa(year), strconv.Itoa(day))
}

func getUserAgentTemplate(user string, email string) string {
	return fmt.Sprintf("github.com/%s/advent-of-code-2026 by %s", user, email)
}

func getCachedInput(cachePath string) (string, bool) {

	b, err := os.ReadFile(cachePath)
	if err != nil || len(b) == 0 {
		return "", false
	}
	return string(b), true
}

func Input(year int, day int) string {

	cachePath := filepath.Join(os.TempDir(), fmt.Sprintf("aoc%s/%s.txt", strconv.Itoa(year), strconv.Itoa(day)))

	content, success := getCachedInput(cachePath)
	if success {
		return content
	}

	cookie := os.Getenv("AOC_COOKIE")
	user := os.Getenv("AOC_USER")
	email := os.Getenv("AOC_EMAIL")

	req, err := http.NewRequest("GET", getUrlTemplate(year, day), nil)
	if err != nil {
		panic(err)
	}

	req.AddCookie(&http.Cookie{
		Name:  "session",
		Value: cookie,
	})

	req.Header.Set("User-Agent", getUserAgentTemplate(user, email))

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		panic(err)
	}

	if err := os.MkdirAll(filepath.Dir(cachePath), 0755); err != nil {
		panic(err)
	}

	if err := os.WriteFile(cachePath, body, 0755); err != nil {
		panic(err)
	}

	return string(body)

}
