package todoist

import (
	"context"
	"net/http"
	"net/url"
)

type Completed struct {
	Items      CompletedItems `json:"items"`
	Projects   interface{}    `json:"projects"`
	NextCursor *string        `json:"next_cursor"`
}

func (c *Client) CompletedAll(ctx context.Context, since, until string, r *Completed) error {
	params := url.Values{
		"since": {since},
		"until": {until},
	}
	return c.doApi(ctx, http.MethodGet, "tasks/completed/by_completion_date", params, &r)
}
