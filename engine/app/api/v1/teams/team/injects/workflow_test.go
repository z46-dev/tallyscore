package injects_test

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/z46-dev/tallyscore/engine/app/api/auth"
	teamroutes "github.com/z46-dev/tallyscore/engine/app/api/v1/teams/team"
	"github.com/z46-dev/tallyscore/engine/config"
	"github.com/z46-dev/tallyscore/engine/db"
)

func TestInjectSubmissionAndGradePublication(t *testing.T) {
	config.Conf.Database.FilePath = filepath.Join(t.TempDir(), "api.db")
	config.Conf.Injects = map[string]*config.InjectConfig{
		"quiz": {
			Name: "Quiz",
			Availability: &config.InjectAvailabilityConfig{
				From: time.Now().UTC().Add(-time.Hour).Format(time.RFC3339),
				Due:  time.Now().UTC().Add(time.Hour).Format(time.RFC3339),
			},
			Quiz: &config.QuizConfig{
				TimeLimitSeconds: 300,
				Questions: []config.QuizQuestionConfig{{
					MultipleChoice: &config.MultipleChoiceConfig{
						Points:  2,
						Choices: []config.QuizChoiceConfig{{Text: "Wrong"}, {Text: "Right", IsCorrect: true}},
					},
				}},
			},
		},
	}

	config.Conf.Teams = map[string]*config.TeamConfig{
		"team1": {ID: "team1", Name: "Team 1", Injects: []string{"quiz"}},
	}

	config.Conf.Users = map[string]*config.UserConfig{
		"team-user": {FullName: "Team User", Password: "team-password", Teams: []string{"team1"}},
		"grader":    {FullName: "Grader", Password: "grader-password", Grader: true},
	}

	if err := db.Init(); err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = db.Driver.Close() })
	if err := db.SyncTeams(); err != nil {
		t.Fatal(err)
	}

	if err := db.SyncInjects(); err != nil {
		t.Fatal(err)
	}

	if err := db.SyncUsers(); err != nil {
		t.Fatal(err)
	}

	var (
		seededUser *db.User
		seedErr    error
	)

	if seededUser, seedErr = db.Users.Select("team-user"); seedErr != nil {
		t.Fatal(seedErr)
	}

	if seededUser.PasswordHash == "team-password" || seededUser.PasswordHash == "" {
		t.Fatal("default plaintext password was not stored as a password hash")
	}

	var app *fiber.App = fiber.New()
	if err := auth.Init(app.Group("/api/v1")); err != nil {
		t.Fatal(err)
	}

	teamroutes.Init(app.Group("/api/v1/teams"))
	if response := request(t, app, http.MethodGet, "/api/v1/teams/team1/injects/quiz", "", ""); response.Code != http.StatusUnauthorized {
		t.Fatalf("unauthenticated inject GET status=%d, want %d", response.Code, http.StatusUnauthorized)
	}

	var (
		teamToken      string                     = login(t, app, "team-user", "team-password")
		forbiddenGrade *httptest.ResponseRecorder = request(t, app, http.MethodPost, "/api/v1/teams/team1/injects/quiz/grade", teamToken, `{"score":1,"published":true}`)
	)

	if forbiddenGrade.Code != http.StatusForbidden {
		t.Fatalf("team user grade status=%d, want %d", forbiddenGrade.Code, http.StatusForbidden)
	}

	var quizResponse *httptest.ResponseRecorder = request(t, app, http.MethodGet, "/api/v1/teams/team1/injects/quiz", teamToken, "")
	if quizResponse.Code != http.StatusOK {
		t.Fatalf("quiz GET status=%d body=%s", quizResponse.Code, quizResponse.Body.String())
	}

	for _, secret := range []string{"is_correct", "correct_answer", "correct_answers"} {
		if strings.Contains(quizResponse.Body.String(), secret) {
			t.Fatalf("public quiz leaked %q: %s", secret, quizResponse.Body.String())
		}
	}

	var submitResponse *httptest.ResponseRecorder = request(t, app, http.MethodPost, "/api/v1/teams/team1/injects/quiz/submissions", teamToken, `{"answers":{"0":1}}`)
	if submitResponse.Code != http.StatusCreated {
		t.Fatalf("submission status=%d body=%s", submitResponse.Code, submitResponse.Body.String())
	}

	var privateStatus *httptest.ResponseRecorder = request(t, app, http.MethodGet, "/api/v1/teams/team1/injects/quiz/submissions", teamToken, "")
	if privateStatus.Code != http.StatusOK || strings.Contains(privateStatus.Body.String(), "score") {
		t.Fatalf("unpublished grade was visible: status=%d body=%s", privateStatus.Code, privateStatus.Body.String())
	}

	var (
		graderToken   string                     = login(t, app, "grader", "grader-password")
		gradeResponse *httptest.ResponseRecorder = request(t, app, http.MethodPost, "/api/v1/teams/team1/injects/quiz/grade", graderToken, `{"score":1.5,"feedback":"Good work","published":true}`)
	)

	if gradeResponse.Code != http.StatusOK {
		t.Fatalf("grade status=%d body=%s", gradeResponse.Code, gradeResponse.Body.String())
	}

	var publicStatus *httptest.ResponseRecorder = request(t, app, http.MethodGet, "/api/v1/teams/team1/injects/quiz/submissions", teamToken, "")
	if publicStatus.Code != http.StatusOK || !strings.Contains(publicStatus.Body.String(), `"score":1.5`) || !strings.Contains(publicStatus.Body.String(), "Good work") {
		t.Fatalf("published grade was not visible: status=%d body=%s", publicStatus.Code, publicStatus.Body.String())
	}

	var (
		team      *db.Team
		lookupErr error
	)

	if team, lookupErr = db.Teams.Select("team1"); lookupErr != nil {
		t.Fatal(lookupErr)
	}

	if team.Score != 1.5 {
		t.Fatalf("published score total=%v, want 1.5", team.Score)
	}

	if err := db.SyncTeams(); err != nil {
		t.Fatal(err)
	}

	if team, lookupErr = db.Teams.Select("team1"); lookupErr != nil {
		t.Fatal(lookupErr)
	}

	if team.Score != 1.5 {
		t.Fatalf("score after restart reconciliation=%v, want 1.5", team.Score)
	}
}

func login(t *testing.T, app *fiber.App, username, password string) (token string) {
	t.Helper()
	var response *httptest.ResponseRecorder = request(t, app, http.MethodPost, "/api/v1/auth/login", "", `{"username":"`+username+`","password":"`+password+`"}`)
	if response.Code != http.StatusOK {
		t.Fatalf("login status=%d body=%s", response.Code, response.Body.String())
	}

	var payload map[string]any
	if err := json.Unmarshal(response.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}

	if token, _ = payload["token"].(string); token == "" {
		t.Fatal("login returned no token")
	}

	return
}

func request(t *testing.T, app *fiber.App, method, path, token, body string) (response *httptest.ResponseRecorder) {
	t.Helper()
	var request *http.Request = httptest.NewRequest(method, path, bytes.NewBufferString(body))
	if body != "" {
		request.Header.Set("Content-Type", "application/json")
	}

	if token != "" {
		request.Header.Set("Authorization", "Bearer "+token)
	}

	response = httptest.NewRecorder()
	if rawResponse, requestErr := app.Test(request, fiber.TestConfig{}); requestErr != nil {
		t.Fatal(requestErr)
	} else {
		var bodyBytes []byte
		if bodyBytes, requestErr = io.ReadAll(rawResponse.Body); requestErr != nil {
			t.Fatal(requestErr)
		}

		response.Code = rawResponse.StatusCode
		response.Body.Write(bodyBytes)
	}

	return
}
