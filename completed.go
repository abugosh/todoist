package main

import (
	"context"
	"fmt"
	"os"
	"time"

	todoist "github.com/sachaos/todoist/lib"

	"github.com/urfave/cli/v2"
)

func CompletedList(c *cli.Context) error {
	client := GetClient(c)

	colorList := ColorList()
	var projectIds []string
	for _, project := range client.Store.Projects {
		projectIds = append(projectIds, project.GetID())
	}
	projectColorHash := GenerateColorHash(projectIds, colorList)
	ex := Filter(c.String("filter"))

	var completed todoist.Completed

	// API v1 requires date range - use flags or default to last 30 days
	now := time.Now().UTC()
	var until, since string
	if c.String("until") != "" {
		until = c.String("until")
	} else {
		until = now.Format(time.RFC3339)
	}
	if c.String("since") != "" {
		since = c.String("since")
	} else {
		since = now.AddDate(0, 0, -30).Format(time.RFC3339)
	}

	if err := client.CompletedAll(context.Background(), since, until, &completed); err != nil {
		return err
	}

	defer writer.Flush()

	if c.Bool("header") {
		writer.Write([]string{"ID", "CompletedDate", "Project", "Content"})
	}

	for _, item := range completed.Items {
		result, err := Eval(ex, item, client.Store.Projects, client.Store.Labels)
		if err != nil {
			return err
		}
		if !result {
			continue
		}
		dt, dtErr := item.DateTime()
		if dtErr != nil {
			fmt.Fprintf(os.Stderr, "warning: item %s: %v\n", item.TaskID, dtErr)
		}
		writer.Write([]string{
			IdFormat(item),
			CompletedDateFormat(dt),
			ProjectFormat(item.ProjectID, client.Store, projectColorHash, c),
			ContentFormat(item),
		})
	}

	return nil
}
