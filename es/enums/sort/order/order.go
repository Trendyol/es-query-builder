package order

// Order represents the sorting order for queries or operations.
//
// Order is a string type used to specify the direction of sorting or ordering
// for query results or data operations. It provides options for ascending or
// descending order.
//
// Example usage:
//
//	var order Order = Asc
//
//	// Use order in a query or operation configuration
//
// Constants:
//   - Asc: Ascending order for sorting or ordering.
//   - Desc: Descending order for sorting or ordering.
type Order string

const (
	// Asc indicates that the results should be sorted in ascending order.
	Asc Order = "asc"

	// Desc indicates that the results should be sorted in descending order.
	Desc Order = "desc"
)

func (order Order) String() string {
	return string(order)
}
