package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/pkg/browser"
	todoist "github.com/sachaos/todoist/lib"
	"github.com/urfave/cli/v2"
)

func Show(c *cli.Context) error {
	client := GetClient(c)

	item_id := c.Args().First()

	item := client.Store.FindItem(item_id)
	if item == nil {
		return IdNotFound
	}

	colorList := ColorList()
	var projectIds []string
	for _, project := range client.Store.Projects {
		projectIds = append(projectIds, project.GetID())
	}
	projectColorHash := GenerateColorHash(projectIds, colorList)

	dt, dtErr := item.DateTime()
	if dtErr != nil {
		fmt.Fprintf(os.Stderr, "warning: item %s: %v\n", item.ID, dtErr)
	}
	records := [][]string{
		[]string{"ID", IdFormat(item)},
		[]string{"Content", ContentFormat(item)},
		[]string{"Project", ProjectFormat(item.ProjectID, client.Store, projectColorHash, c)},
		[]string{"Labels", item.LabelsString(client.Store)},
		[]string{"Priority", PriorityFormat(item.Priority)},
		[]string{"DueDate", DueDateFormat(dt, item.AllDay)},
		[]string{"URL", strings.Join(todoist.GetContentURL(item), ",")},
	}
	defer writer.Flush()

	for _, record := range records {
		writer.Write(record)
	}

	if todoist.HasURL(item) {
		if c.Bool("browse") {
			for _, url := range todoist.GetContentURL(item) {
				browser.OpenURL(url)
			}
		}
	}
	return nil
}
