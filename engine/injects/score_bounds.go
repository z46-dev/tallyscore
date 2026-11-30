package injects

import (
	"math"

	"github.com/z46-dev/tallyscore/engine/config"
)

// ScoreBounds returns the minimum and maximum configured score for an inject.
func ScoreBounds(inject *config.InjectConfig) (minimum, maximum float64) {
	switch {
	case inject.DocumentUpload != nil:
		maximum = inject.DocumentUpload.Points
	case inject.ExternalGrading != nil:
		maximum = inject.ExternalGrading.Points
	case inject.Quiz != nil:
		for _, question := range inject.Quiz.Questions {
			switch {
			case question.MultipleChoice != nil:
				points := question.MultipleChoice.Points
				minimum += math.Min(0, points)
				maximum += math.Max(0, points)
			case question.MultipleSelect != nil:
				var questionMin, questionMax float64
				for _, choice := range question.MultipleSelect.Choices {
					if choice.IsCorrect {
						questionMax += math.Max(0, question.MultipleSelect.PointsForCorrect)
					} else {
						questionMin += math.Min(0, question.MultipleSelect.PointsForIncorrect)
					}
				}
				minimum += math.Max(questionMin, question.MultipleSelect.MinimumPointsForQuestion)
				maximum += math.Max(questionMax, question.MultipleSelect.MinimumPointsForQuestion)
			case question.Matching != nil:
				count := float64(len(question.Matching.Pairs))
				minimum += math.Max(count*question.Matching.PointsForIncorrect, question.Matching.MinimumPointsForQuestion)
				maximum += math.Max(count*question.Matching.PointsForCorrect, question.Matching.MinimumPointsForQuestion)
			case question.Ordering != nil:
				count := float64(len(question.Ordering.Items))
				minimum += math.Max(count*question.Ordering.PointsForIncorrect, question.Ordering.MinimumPointsForQuestion)
				maximum += math.Max(count*question.Ordering.PointsForCorrect, question.Ordering.MinimumPointsForQuestion)
			case question.TrueFalse != nil:
				minimum += math.Min(0, question.TrueFalse.Points)
				maximum += math.Max(0, question.TrueFalse.Points)
			case question.NumberInput != nil:
				minimum += math.Min(0, question.NumberInput.Points)
				maximum += math.Max(0, question.NumberInput.Points)
			case question.TextInput != nil:
				minimum += math.Min(0, question.TextInput.Points)
				maximum += math.Max(0, question.TextInput.Points)
			}
		}
	}
	return
}
