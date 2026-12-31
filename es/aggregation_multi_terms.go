package es

import (
	CollectMode "github.com/Trendyol/es-query-builder/es/enums/collect-mode"
)

type multiTermsAggType Object

type termAggType Object

// MultiTermsAgg creates a multi-terms aggregation using the specified term aggregations.
//
// Multi-terms aggregation is similar to a terms aggregation but allows specifying multiple fields
// for bucketing documents.
//
// Requires Elasticsearch 7.12+. ES 7.10.x returns
// "Unknown aggregation type [multi_terms]" on search.
//
// Example usage:
//
//	agg := es.MultiTermsAgg(es.TermAgg("category"), es.TermAgg("brand"))
//	// agg now contains an multiTermsAggType object that groups documents by category and brand.
//
// Elasticsearch requires at least two terms entries.
//
// Parameters:
//   - first: The first term aggregation defining a field or script for bucketing.
//   - second: The second term aggregation defining a field or script for bucketing.
//   - rest: Additional term aggregations defining more fields or scripts for bucketing.
//
// Returns:
//
//	An es.multiTermsAggType object representing the multi-terms aggregation.
func MultiTermsAgg(first termAggType, second termAggType, rest ...termAggType) multiTermsAggType {
	terms := make([]termAggType, 0, 2+len(rest))
	terms = append(terms, first, second)
	terms = append(terms, rest...)
	return multiTermsAggType{
		"multi_terms": Object{
			"terms": terms,
		},
	}
}

// TermAgg creates a term aggregation for the given field.
//
// A term aggregation is used to bucket documents based on unique values of a field.
//
// Example usage:
//
//	term := es.TermAgg("category")
//	// term now represents a field-based term aggregation.
//
// Parameters:
//   - field: The field to group documents by.
//
// Returns:
//
//	A termAggType object representing the term aggregation.
func TermAgg(field string) termAggType {
	return termAggType{
		"field": field,
	}
}

// Missing sets a default value to use for documents that do not contain the field.
//
// The missing value belongs on each terms entry of a multi_terms aggregation.
//
// Example usage:
//
//	term := es.TermAgg("product").Missing("Product Z")
//	// Documents without "product" will be assigned "Product Z".
//
// Parameters:
//   - missing: The value to use when a document lacks the field.
//
// Returns:
//
//	An es.termAggType object with the "missing" field set.
func (term termAggType) Missing(missing any) termAggType {
	term["missing"] = missing
	return term
}

// Script sets a script to compute dynamic bucket values instead of using a field.
//
// Elasticsearch rejects a multi_terms entry that sets both field and script,
// so Script replaces the field on that term entry.
//
// Example usage:
//
//	term := es.TermAgg("category").Script(es.ScriptSource("doc['category'].value + '_modified'", ScriptLanguage.Painless))
//
// Parameters:
//   - script: A script for computing dynamic term values.
//
// Returns:
//
//	An es.termAggType object with the "script" field set.
func (term termAggType) Script(script scriptType) termAggType {
	if script == nil {
		return term
	}
	delete(term, "field")
	term["script"] = script
	return term
}

// Size sets the maximum number of buckets to return.
//
// Example usage:
//
//	agg := es.MultiTermsAgg(es.TermAgg("category"), es.TermAgg("brand")).Size(10)
//	// Limits the number of buckets to 10.
//
// Parameters:
//   - size: The maximum number of buckets.
//
// Returns:
//
//	An es.multiTermsAggType object with the "size" field set.
func (multiTerms multiTermsAggType) Size(size int) multiTermsAggType {
	return multiTerms.putInTheField("size", size)
}

// ShardSize sets the number of term buckets per shard before merging.
//
// Example usage:
//
//	agg := es.MultiTermsAgg(es.TermAgg("category"), es.TermAgg("brand")).ShardSize(1000)
//
// Parameters:
//   - shardSize: The number of term buckets per shard.
//
// Returns:
//
//	An es.multiTermsAggType object with the "shard_size" field set.
func (multiTerms multiTermsAggType) ShardSize(shardSize float64) multiTermsAggType {
	return multiTerms.putInTheField("shard_size", shardSize)
}

// MinDocCount sets the minimum document count required for a term to be included in the results.
//
// Example usage:
//
//	agg := es.MultiTermsAgg(es.TermAgg("category"), es.TermAgg("brand")).MinDocCount(5)
//	// Only includes terms that appear in at least 5 documents.
//
// Parameters:
//   - minDocCount: The minimum document count for a term to be included.
//
// Returns:
//
//	An es.multiTermsAggType object with the "min_doc_count" field set.
func (multiTerms multiTermsAggType) MinDocCount(minDocCount int) multiTermsAggType {
	return multiTerms.putInTheField("min_doc_count", minDocCount)
}

// CollectMode sets the collection mode for the multi-terms aggregation.
//
// Example usage:
//
//	agg := es.MultiTermsAgg(es.TermAgg("category"), es.TermAgg("brand")).CollecMode(CollectMode.BreadthFirst)
//
// Parameters:
//   - collectMode: The collection mode (e.g., "depth_first", "breadth_first").
//
// Returns:
//
//	An es.multiTermsAggType object with the "collect_mode" field set.
func (multiTerms multiTermsAggType) CollectMode(collectMode CollectMode.CollectMode) multiTermsAggType {
	return multiTerms.putInTheField("collect_mode", collectMode)
}

// Order sets the sorting order for term buckets.
//
// Example usage:
//
//	agg := es.MultiTermsAgg(es.TermAgg("category"), es.TermAgg("brand")).Order(es.Order("_count", "desc"))
//
// Parameters:
//   - orders: A variadic list of ordering rules.
//
// Returns:
//
//	An es.multiTermsAggType object with the "order" field set.
func (multiTerms multiTermsAggType) Order(orders ...aggOrder) multiTermsAggType {
	if len(orders) == 1 && orders[0] == nil {
		return multiTerms
	}
	return multiTerms.putInTheField("order", orders)
}

// Meta adds metadata to the multi-terms aggregation.
//
// This can store additional information that does not affect the aggregation execution.
//
// Example usage:
//
//	agg := es.MultiTermsAgg(es.TermAgg("category"), es.TermAgg("brand")).Meta("description", "Multi-terms aggregation")
//
// Parameters:
//   - key: Metadata key.
//   - value: Metadata value.
//
// Returns:
//
//	A modified es.multiTermsAggType with the meta field set.
func (multiTerms multiTermsAggType) Meta(key string, value any) multiTermsAggType {
	meta, ok := multiTerms["meta"].(Object)
	if !ok {
		meta = Object{}
	}
	meta[key] = value
	multiTerms["meta"] = meta
	return multiTerms
}

// Aggs adds sub-aggregations to the multi-terms aggregation.
//
// Example usage:
//
//	agg := es.MultiTermsAgg(es.TermAgg("category"), es.TermAgg("brand")).Aggs(es.Agg("avg_price", es.AvgAgg("price")))
//
// Parameters:
//   - aggs: A variadic list of aggsType representing sub-aggregations.
//
// Returns:
//
//	An es.multiTermsAggType object with the specified sub-aggregations added.
func (multiTerms multiTermsAggType) Aggs(aggs ...aggsType) multiTermsAggType {
	return genericPutAggsInRoot(multiTerms, aggs)
}

func (multiTerms multiTermsAggType) putInTheField(key string, value any) multiTermsAggType {
	return genericPutInTheField(multiTerms, "multi_terms", key, value)
}
