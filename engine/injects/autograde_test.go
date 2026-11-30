package injects

import (
	"testing"

	"github.com/z46-dev/tallyscore/engine/config"
)

func TestAutogradeMixedQuiz(t *testing.T) {
	var quiz config.QuizConfig = config.QuizConfig{Questions: []config.QuizQuestionConfig{
		{MultipleChoice: &config.MultipleChoiceConfig{Points: 2, Choices: []config.QuizChoiceConfig{{}, {IsCorrect: true}}}},
		{MultipleSelect: &config.MultipleSelectConfig{PointsForCorrect: 1, PointsForIncorrect: -1, MinimumPointsForQuestion: -1, Choices: []config.QuizChoiceConfig{{IsCorrect: true}, {}, {IsCorrect: true}}}},
		{TextInput: &config.TextInputConfig{Points: 3}},
	}}
	var score float64
	var needsManual bool
	var err error
	if score, needsManual, err = Autograde(&quiz, []byte(`{"0":1,"1":[0,1],"2":"answer"}`)); err != nil {
		t.Fatalf("Autograde returned an error: %v", err)
	}
	if score != 2 || !needsManual {
		t.Fatalf("Autograde returned score=%v, needsManual=%t; want score=2 and manual grading", score, needsManual)
	}
}

func TestAutogradeRejectsOutOfRangeChoice(t *testing.T) {
	var quiz config.QuizConfig = config.QuizConfig{Questions: []config.QuizQuestionConfig{
		{MultipleChoice: &config.MultipleChoiceConfig{Points: 1, Choices: []config.QuizChoiceConfig{{IsCorrect: true}}}},
	}}
	if _, _, err := Autograde(&quiz, []byte(`{"0":3}`)); err == nil {
		t.Fatal("Autograde accepted an out-of-range choice")
	}
}
