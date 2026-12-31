package functionscoremode

// ScoreMode represents the different scoring modes for function_score queries.
//
// ScoreMode is a string type used to specify how scores computed by the
// individual scoring functions should be combined.
//
// Example usage:
//
//	var mode ScoreMode = Sum
//
//	// Use mode in a function_score query configuration
//
// Constants:
//   - Multiply: Multiply the scores of the scoring functions.
//   - Sum: Sum the scores of the scoring functions.
//   - Avg: Average the scores of the scoring functions.
//   - First: Use the score of the first matching function.
//   - Max: Use the maximum score among the scoring functions.
//   - Min: Use the minimum score among the scoring functions.
type ScoreMode string

const (
	// Multiply indicates that the scores of the scoring functions should be multiplied.
	Multiply ScoreMode = "multiply"

	// Sum indicates that the scores of the scoring functions should be summed.
	Sum ScoreMode = "sum"

	// Avg indicates that the scores of the scoring functions should be averaged.
	Avg ScoreMode = "avg"

	// First indicates that the score of the first matching function should be used.
	First ScoreMode = "first"

	// Max indicates that the maximum score among the scoring functions should be used.
	Max ScoreMode = "max"

	// Min indicates that the minimum score among the scoring functions should be used.
	Min ScoreMode = "min"
)

func (scoreMode ScoreMode) String() string {
	return string(scoreMode)
}
