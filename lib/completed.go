package todoist

import (
	"context"
	"net/http"
	"net/url"
)

type Completed struct {
	Items    CompletedItems `json:"items"`
	Projects interface{}    `json:"projects"`
}

func (c *Client) CompletedAll(ctx context.Context, r *Completed) error {
	return c.doApi(ctx, http.MethodPost, "tasks/completed/by_completion_date", url.Values{}, &r)
}
