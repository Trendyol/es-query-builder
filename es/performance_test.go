package es

import (
	"strconv"
	"testing"
)

var benchmarkResult any

func BenchmarkBoolFilterChained(b *testing.B) {
	items := make([]any, 16)
	for i := range items {
		items[i] = Object{"term": i}
	}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		query := Bool().Filter(items[:1]...)
		benchmarkResult = query.Filter(items...)
	}
}

func BenchmarkSourceIncludesChained(b *testing.B) {
	fields := []string{"a", "b", "c", "d", "e", "f", "g", "h", "i", "j", "k", "l", "m", "n", "o", "p"}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		query := Object{}.SourceIncludes("first")
		benchmarkResult = query.SourceIncludes(fields...)
	}
}

func BenchmarkNewAggs32(b *testing.B) {
	aggs := make([]aggsType, 32)
	for i := range aggs {
		aggs[i] = aggsType{strconv.Itoa(i): Object{"value": i}}
	}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		benchmarkResult = NewAggs(aggs...)
	}
}
