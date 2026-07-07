package queue

// Queue is a type-safe view over a Backend for messages of a single type T.
// It removes the need for callers to pass pointers and perform type assertions,
// wrapping the untyped Backend API with compile-time type safety.
//
// The zero value is not usable; create one with New or NewWithBackend.
type Queue[T any] struct {
	backend Backend
	name    string
}

// New creates a type-safe Queue that uses the package-level default backend.
// The default backend is resolved on every operation, so calls to Use are
// reflected by queues created with New, just like the package-level functions.
func New[T any](name string) *Queue[T] {
	return &Queue[T]{name: name}
}

// NewWithBackend creates a type-safe Queue backed by the provided backend.
func NewWithBackend[T any](backend Backend, name string) *Queue[T] {
	return &Queue[T]{backend: backend, name: name}
}

// Put adds value to the end of the queue.
func (q *Queue[T]) Put(value T) error {
	return q.resolve().Put(q.name, value)
}

// Get removes the first element from the queue and returns it.
func (q *Queue[T]) Get() (T, error) {
	var value T
	err := q.resolve().Get(q.name, &value)
	return value, err
}

// Remove deletes the queue.
func (q *Queue[T]) Remove() error {
	return q.resolve().RemoveQueue(q.name)
}

// resolve returns the queue's backend, falling back to the package-level
// default when the queue was created with New.
func (q *Queue[T]) resolve() Backend {
	if q.backend != nil {
		return q.backend
	}

	return b
}
