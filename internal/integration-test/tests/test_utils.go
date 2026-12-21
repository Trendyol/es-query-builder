package tests

import (
	"context"
	"fmt"

	"integration-tests/repository"

	"github.com/bayraktugrul/go-await"
)

func OmitError[T any](value T, err error) T {
	if err != nil {
		panic(fmt.Sprintf("error omitted for value: %v. error: %s", value, err.Error()))
	}
	return value
}

func MapKeys[K comparable, V any](dict map[K]V) []K {
	result := make([]K, 0, len(dict))
	for key := range dict {
		result = append(result, key)
	}
	return result
}

func MapValues[K comparable, V any](dict map[K]V) []V {
	result := make([]V, 0, len(dict))
	for _, value := range dict {
		result = append(result, value)
	}
	return result
}

func WaitExists[ID comparable, T any](ctx context.Context, repository repository.BaseGenericRepository[ID, T], id ID) {
	var lastErr error
	if err := await.New().Await(func() bool {
		exists, existsErr := repository.Exists(ctx, id)
		if existsErr != nil {
			lastErr = existsErr
			return false
		}
		return exists
	}); err != nil {
		if lastErr != nil {
			panic(fmt.Sprintf("WaitExists failed for id %v: %v", id, lastErr))
		}
		panic(fmt.Sprintf("WaitExists timed out for id %v: %v", id, err))
	}
}
