package busha

import (
	"net/url"
	"strconv"
)

type Pagination struct {
	CurrentEntriesSize int    `json:"current_entries_size"`
	NextCursor         string `json:"next_cursor,omitempty"`
	PrevCursor         string `json:"prev_cursor,omitempty"`
}

type ListOptions struct {
	Limit  int
	Cursor string
	Sort   SortOrder
}

func (o ListOptions) apply(q url.Values) url.Values {
	if q == nil {
		q = url.Values{}
	}
	if o.Limit > 0 {
		q.Set("limit", strconv.Itoa(o.Limit))
	}
	if o.Cursor != "" {
		q.Set("cursor", o.Cursor)
	}
	if o.Sort != "" {
		q.Set("sort", string(o.Sort))
	}
	return q
}
