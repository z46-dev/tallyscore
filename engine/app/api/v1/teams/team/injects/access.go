package injects

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/z46-dev/tallyscore/engine/app/api/auth"
	"github.com/z46-dev/tallyscore/engine/config"
	"github.com/z46-dev/tallyscore/engine/db"
)

// AuthorizeTeam allows graders or members of the requested team to access its injects.
func AuthorizeTeam(ctx fiber.Ctx, teamID string) (user *db.User, err error) {
	user = auth.User(ctx)
	if user == nil {
		err = fiber.ErrUnauthorized
		return
	}

	if !user.Grader && !db.UserHasTeam(user, teamID) {
		err = fiber.ErrForbidden
	}

	return
}

// AssignedInject returns a configured inject only when it is assigned to the requested team.
func AssignedInject(teamID, injectID string) (inject *config.InjectConfig, err error) {
	var assignment *db.TeamInject
	if assignment, err = db.TeamInjects.Select(teamID + "/" + injectID); err != nil {
		err = fiber.ErrInternalServerError
		return
	} else if assignment == nil {
		err = fiber.ErrNotFound
		return
	}

	if inject = config.Conf.Injects[injectID]; inject == nil {
		err = fiber.ErrNotFound
	}

	return
}

// Available reports whether the inject is within its configured submission window.
func Available(inject *config.InjectConfig, now time.Time) (available bool) {
	if inject.Availability == nil {
		return
	}

	var (
		from time.Time
		due  time.Time
	)

	if from, _ = time.Parse(time.RFC3339Nano, inject.Availability.From); from.After(now) {
		return
	}

	if due, _ = time.Parse(time.RFC3339Nano, inject.Availability.Due); !due.IsZero() && now.After(due) {
		return
	}

	available = true
	return
}

// PublicView returns an inject without exposing answer keys or private file paths.
func PublicView(inject *config.InjectConfig, teamID string) (view map[string]any, err error) {
	var encoded []byte
	if encoded, err = json.Marshal(inject); err != nil {
		return
	}

	if err = json.Unmarshal(encoded, &view); err != nil {
		return
	}

	if instructions, ok := view["instructions"].(map[string]any); ok {
		if file, _ := instructions["document_file"].(string); file != "" {
			delete(instructions, "document_file")
			instructions["document_url"] = fmt.Sprintf("/api/v1/teams/%s/injects/%s/instructions", teamID, inject.ID)
		}
	}

	if quiz, ok := view["quiz"].(map[string]any); ok {
		cleanQuiz(quiz)
	}

	return
}

// GraderView returns an inject with quiz answer keys for authenticated graders.
func GraderView(inject *config.InjectConfig, teamID string) (view map[string]any, err error) {
	var encoded []byte
	if encoded, err = json.Marshal(inject); err != nil {
		return
	}
	if err = json.Unmarshal(encoded, &view); err != nil {
		return
	}
	if instructions, ok := view["instructions"].(map[string]any); ok {
		if file, _ := instructions["document_file"].(string); file != "" {
			delete(instructions, "document_file")
			instructions["document_url"] = fmt.Sprintf("/api/v1/teams/%s/injects/%s/instructions", teamID, inject.ID)
		}
	}
	if quiz, ok := view["quiz"].(map[string]any); ok {
		graderQuiz(quiz)
	}
	return
}

func graderQuiz(quiz map[string]any) {
	var questions, ok = quiz["questions"].([]any)
	if !ok {
		return
	}
	for index, value := range questions {
		if question, ok := value.(map[string]any); ok {
			question["id"] = index
			graderOptions(question, "multiple_choice", "choices")
			graderOptions(question, "multiple_select", "choices")
			graderOptions(question, "matching", "pairs")
			graderOptions(question, "ordering", "items")
		}
	}
	quiz["questions"] = questions
}

func graderOptions(question map[string]any, section, listKey string) {
	var data, ok = question[section].(map[string]any)
	if !ok {
		return
	}
	var items []any
	if items, ok = data[listKey].([]any); !ok {
		return
	}
	for index, value := range items {
		if item, ok := value.(map[string]any); ok {
			item["id"] = index
		}
	}
	data[listKey] = items
}

func cleanQuiz(quiz map[string]any) {
	var questions, ok = quiz["questions"].([]any)
	if !ok {
		return
	}

	for index, value := range questions {
		if question, ok := value.(map[string]any); ok {
			question["id"] = index
			cleanOptions(question, "multiple_choice", "choices", "shuffle_choices")
			cleanOptions(question, "multiple_select", "choices", "shuffle_choices")
			cleanOptions(question, "matching", "pairs", "shuffle_left_side")
			cleanOptions(question, "ordering", "items", "")
			stripAnswerKeys(question)
		}
	}

	if shuffle, _ := quiz["shuffle_questions"].(bool); shuffle {
		rand.Shuffle(len(questions), func(left, right int) { questions[left], questions[right] = questions[right], questions[left] })
	}

	quiz["questions"] = questions
}

func cleanOptions(question map[string]any, section, listKey, shuffleKey string) {
	var data, ok = question[section].(map[string]any)
	if !ok {
		return
	}

	var items []any
	if items, ok = data[listKey].([]any); !ok {
		return
	}

	for index, value := range items {
		if item, ok := value.(map[string]any); ok {
			item["id"] = index
			stripAnswerKeys(item)
		}
	}

	if shuffleKey != "" {
		if shuffle, _ := data[shuffleKey].(bool); shuffle {
			rand.Shuffle(len(items), func(left, right int) { items[left], items[right] = items[right], items[left] })
		}
	}

	data[listKey] = items
}

func stripAnswerKeys(value any) {
	switch typed := value.(type) {
	case map[string]any:
		delete(typed, "is_correct")
		delete(typed, "correct_answer")
		delete(typed, "correct_answers")
		for _, child := range typed {
			stripAnswerKeys(child)
		}
	case []any:
		for _, child := range typed {
			stripAnswerKeys(child)
		}
	}
}
