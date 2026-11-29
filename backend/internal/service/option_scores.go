package service

import (
	"fmt"
	"strings"

	"github.com/artamananda/tryout-sample/internal/exception"
	pq "github.com/lib/pq"
)

// normalizeOptionScores validates per-option weights (TKP 1-5). An empty list
// means "no explicit weights". When given, there must be one weight per option.
func normalizeOptionScores(scores []int, options []string) (pq.Int64Array, error) {
	if len(scores) == 0 {
		return nil, nil
	}
	if len(scores) != len(options) {
		return nil, exception.BadRequestError{Message: fmt.Sprintf("option_scores harus berisi %d nilai, satu per opsi", len(options))}
	}
	normalized := make(pq.Int64Array, 0, len(scores))
	for _, score := range scores {
		if score < 0 || score > 5 {
			return nil, exception.BadRequestError{Message: "setiap nilai option_scores harus 0 sampai 5"}
		}
		normalized = append(normalized, int64(score))
	}
	return normalized, nil
}

func toIntSlice(values pq.Int64Array) []int {
	if len(values) == 0 {
		return nil
	}
	result := make([]int, len(values))
	for i, value := range values {
		result[i] = int(value)
	}
	return result
}

// validateDistinctOptions rejects a question whose choices repeat. Answers are
// stored as option text, so two equal choices cannot be told apart: picking
// one marked both in the tryout page, and they could carry different weights.
func validateDistinctOptions(options []string) error {
	seen := map[string]int{}
	for i, option := range options {
		key := strings.ToLower(strings.TrimSpace(option))
		if key == "" {
			continue
		}
		if first, ok := seen[key]; ok {
			return exception.BadRequestError{Message: fmt.Sprintf("pilihan %c dan %c sama persis (%q); setiap pilihan jawaban harus berbeda", 'A'+rune(first), 'A'+rune(i), strings.TrimSpace(option))}
		}
		seen[key] = i
	}
	return nil
}
