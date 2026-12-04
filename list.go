package yovo

import (
	"context"
	"iter"
)

// List is a paginated API response.
type List[T any] struct {
	Object        string `json:"object"`
	Data          []T    `json:"data"`
	HasMore       bool   `json:"has_more"`
	StartingAfter string `json:"starting_after,omitempty"` // subscriptions may echo cursor
	APIResource
}

// listPageFunc fetches one page. startingAfter is the cursor for the next page.
type listPageFunc[T any] func(ctx context.Context, startingAfter *string) (*List[T], error)

// listAll iterates every page. Default page size is 100 when limit is unset by the caller.
func listAll[T any](ctx context.Context, fetch listPageFunc[T], getID func(*T) string, nextCursor func(*List[T]) *string) iter.Seq2[*T, error] {
	return func(yield func(*T, error) bool) {
		var startingAfter *string
		for {
			page, err := fetch(ctx, startingAfter)
			if err != nil {
				yield(nil, err)
				return
			}
			if page == nil || len(page.Data) == 0 {
				return
			}
			for i := range page.Data {
				item := &page.Data[i]
				if !yield(item, nil) {
					return
				}
			}
			if !page.HasMore {
				return
			}
			if nextCursor != nil {
				if c := nextCursor(page); c != nil && *c != "" {
					startingAfter = c
					continue
				}
			}
			last := &page.Data[len(page.Data)-1]
			id := getID(last)
			if id == "" {
				return
			}
			startingAfter = &id
		}
	}
}
