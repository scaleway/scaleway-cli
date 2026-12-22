package fetch

import (
	"context"
	"sync"
)

// DeleteOptions carries options for a deletion.
type DeleteOptions struct {
	Recursive bool
}

type Deleter[L Locality] interface {
	Fetcher[L]
	Delete(ctx context.Context, locality L, projectID string, id string, opts DeleteOptions) error
}

type DeleteFunc func(ctx context.Context, locality string, projectID string, id string, opts DeleteOptions) error

var (
	deletersMu sync.Mutex
	deleters   = make(map[string]DeleteFunc)
)

func RegisterDeleter[L Locality](factory func() Deleter[L]) {
	RegisterFetcher(func() Fetcher[L] { return factory() })

	d := factory()
	key := d.Namespace() + "-" + d.Resource()

	deletersMu.Lock()
	defer deletersMu.Unlock()
	if _, exists := deleters[key]; exists {
		panic("fetch: duplicate deleter registration for product key: " + key)
	}
	deleters[key] = func(ctx context.Context, locality string, projectID string, id string, opts DeleteOptions) error {
		return factory().Delete(ctx, L(locality), projectID, id, opts)
	}
}

func GetDeleter(product string) (DeleteFunc, bool) {
	deletersMu.Lock()
	defer deletersMu.Unlock()
	d, ok := deleters[product]

	return d, ok
}
