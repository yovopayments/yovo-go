package yovo

import (
	"net/url"
	"strconv"
)

// Metadata is flat key/value data on sessions, customers, products, subscriptions.
// A nil map value encodes as JSON null (clear a key on customer PATCH merge).
type Metadata map[string]any

// String returns a pointer to s (optional request fields).
func String(s string) *string { return &s }

// Int64 returns a pointer to n (optional request fields).
func Int64(n int64) *int64 { return &n }

// Bool returns a pointer to b (optional request fields).
func Bool(b bool) *bool { return &b }

// Float64 returns a pointer to f (optional request fields).
func Float64(f float64) *float64 { return &f }

// RangeQuery encodes created[gte]/created[lt] style filters.
type RangeQuery struct {
	GT  *int64
	GTE *int64
	LT  *int64
	LTE *int64
}

func (r *RangeQuery) appendQuery(values url.Values, key string) {
	if r == nil {
		return
	}
	if r.GT != nil {
		values.Set(key+"[gt]", strconv.FormatInt(*r.GT, 10))
	}
	if r.GTE != nil {
		values.Set(key+"[gte]", strconv.FormatInt(*r.GTE, 10))
	}
	if r.LT != nil {
		values.Set(key+"[lt]", strconv.FormatInt(*r.LT, 10))
	}
	if r.LTE != nil {
		values.Set(key+"[lte]", strconv.FormatInt(*r.LTE, 10))
	}
}

// ListParams is shared pagination for list endpoints.
type ListParams struct {
	Limit         *int64
	StartingAfter *string
}

func (p *ListParams) appendListQuery(values url.Values) {
	if p == nil {
		return
	}
	if p.Limit != nil {
		values.Set("limit", strconv.FormatInt(*p.Limit, 10))
	}
	if p.StartingAfter != nil {
		values.Set("starting_after", *p.StartingAfter)
	}
}

func setQueryString(values url.Values, key string, v *string) {
	if v != nil {
		values.Set(key, *v)
	}
}

func setQueryInt64(values url.Values, key string, v *int64) {
	if v != nil {
		values.Set(key, strconv.FormatInt(*v, 10))
	}
}

func setQueryBool(values url.Values, key string, v *bool) {
	if v != nil {
		values.Set(key, strconv.FormatBool(*v))
	}
}
