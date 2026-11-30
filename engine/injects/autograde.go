package injects

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"strconv"

	"github.com/z46-dev/tallyscore/engine/config"
)

// Autograde scores objective quiz questions and reports whether text answers need manual grading.
func Autograde(quiz *config.QuizConfig, raw []byte) (score float64, needsManual bool, err error) {
	var answers map[string]json.RawMessage
	if err = json.Unmarshal(raw, &answers); err != nil {
		err = fmt.Errorf("answers must be a JSON object keyed by question ID: %w", err)
		return
	}
	for id := range answers {
		var questionID int
		if questionID, err = strconv.Atoi(id); err != nil || questionID < 0 || questionID >= len(quiz.Questions) {
			err = fmt.Errorf("unknown question ID %q", id)
			return
		}
	}
	for questionID, question := range quiz.Questions {
		var rawAnswer json.RawMessage
		var ok bool
		if rawAnswer, ok = answers[strconv.Itoa(questionID)]; !ok {
			err = fmt.Errorf("answer for question %d is required", questionID)
			return
		}
		switch {
		case question.MultipleChoice != nil:
			var selected int
			if err = decodeAnswer(rawAnswer, &selected); err != nil {
				return
			}
			if !validChoice(selected, question.MultipleChoice.Choices) {
				err = fmt.Errorf("invalid choice for question %d", questionID)
				return
			}
			if question.MultipleChoice.Choices[selected].IsCorrect {
				score += question.MultipleChoice.Points
			}
		case question.MultipleSelect != nil:
			var selected []int
			if err = decodeAnswer(rawAnswer, &selected); err != nil {
				return
			}
			var questionScore float64
			var seen map[int]bool = make(map[int]bool)
			for _, choiceID := range selected {
				if !validChoice(choiceID, question.MultipleSelect.Choices) || seen[choiceID] {
					err = fmt.Errorf("invalid or repeated choice for question %d", questionID)
					return
				}
				seen[choiceID] = true
				if question.MultipleSelect.Choices[choiceID].IsCorrect {
					questionScore += question.MultipleSelect.PointsForCorrect
				} else {
					questionScore += question.MultipleSelect.PointsForIncorrect
				}
			}
			score += math.Max(questionScore, question.MultipleSelect.MinimumPointsForQuestion)
		case question.TrueFalse != nil:
			var answer bool
			if err = decodeAnswer(rawAnswer, &answer); err != nil {
				return
			}
			if answer == question.TrueFalse.CorrectAnswer {
				score += question.TrueFalse.Points
			}
		case question.NumberInput != nil:
			var answer float64
			if err = decodeAnswer(rawAnswer, &answer); err != nil {
				return
			}
			var margin config.MarginOfErrorConfig
			if question.NumberInput.MarginOfError != nil {
				margin = *question.NumberInput.MarginOfError
			}
			for _, correct := range question.NumberInput.CorrectAnswers {
				if answer >= correct-margin.Below && answer <= correct+margin.Above {
					score += question.NumberInput.Points
					break
				}
			}
		case question.Matching != nil:
			var mapping map[string]int
			if err = decodeAnswer(rawAnswer, &mapping); err != nil {
				return
			}
			if len(mapping) != len(question.Matching.Pairs) {
				err = fmt.Errorf("matching answer for question %d has the wrong number of pairs", questionID)
				return
			}
			var questionScore float64
			var seen map[int]bool = make(map[int]bool)
			for leftID := range question.Matching.Pairs {
				var key string = strconv.Itoa(leftID)
				rightID, ok := mapping[key]
				if !ok || rightID < 0 || rightID >= len(question.Matching.Pairs) || seen[rightID] {
					err = fmt.Errorf("invalid matching answer for question %d", questionID)
					return
				}
				seen[rightID] = true
				if rightID == leftID {
					questionScore += question.Matching.PointsForCorrect
				} else {
					questionScore += question.Matching.PointsForIncorrect
				}
			}
			score += math.Max(questionScore, question.Matching.MinimumPointsForQuestion)
		case question.Ordering != nil:
			var order []int
			if err = decodeAnswer(rawAnswer, &order); err != nil {
				return
			}
			if len(order) != len(question.Ordering.Items) {
				err = fmt.Errorf("ordering answer for question %d has the wrong number of items", questionID)
				return
			}
			var questionScore float64
			var seen map[int]bool = make(map[int]bool)
			for position, itemID := range order {
				if itemID < 0 || itemID >= len(order) || seen[itemID] {
					err = fmt.Errorf("invalid ordering answer for question %d", questionID)
					return
				}
				seen[itemID] = true
				if itemID == position {
					questionScore += question.Ordering.PointsForCorrect
				} else {
					questionScore += question.Ordering.PointsForIncorrect
				}
			}
			score += math.Max(questionScore, question.Ordering.MinimumPointsForQuestion)
		case question.TextInput != nil:
			var answer string
			if err = decodeAnswer(rawAnswer, &answer); err != nil {
				return
			}
			needsManual = true
		default:
			err = fmt.Errorf("question %d has no supported answer type", questionID)
			return
		}
	}
	return
}

func decodeAnswer(raw json.RawMessage, target any) (err error) {
	err = json.NewDecoder(bytes.NewReader(raw)).Decode(target)
	if err != nil {
		err = fmt.Errorf("invalid answer: %w", err)
	}
	return
}

func validChoice(id int, choices []config.QuizChoiceConfig) bool {
	return id >= 0 && id < len(choices)
}
