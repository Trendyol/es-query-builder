package functionscoremode_test

import (
	"testing"

	ScoreMode "github.com/Trendyol/es-query-builder/es/enums/function-score-mode"

	"github.com/Trendyol/es-query-builder/test/assert"
)

func Test_FunctionScoreModeString(t *testing.T) {
	tests := []struct {
		mode   ScoreMode.ScoreMode
		result string
	}{
		{ScoreMode.Multiply, "multiply"},
		{ScoreMode.Sum, "sum"},
		{ScoreMode.Avg, "avg"},
		{ScoreMode.First, "first"},
		{ScoreMode.Max, "max"},
		{ScoreMode.Min, "min"},
	}

	for _, test := range tests {
		t.Run(test.result, func(t *testing.T) {
			assert.Equal(t, test.result, test.mode.String())
		})
	}
}
