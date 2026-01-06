package todoist

import (
	"encoding/json"
	"sort"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestItem_DateTime_DateOnly(t *testing.T) {
	item := Item{
		Due: &Due{Date: "2024-01-15"},
	}

	dt, err := item.DateTime()
	assert.NoError(t, err)
	assert.Equal(t, 2024, dt.Year())
	assert.Equal(t, time.January, dt.Month())
	assert.Equal(t, 15, dt.Day())
}

func TestItem_DateTime_DateTimeNoTimezone(t *testing.T) {
	item := Item{
		Due: &Due{Date: "2024-01-15T14:30:00"},
	}

	dt, err := item.DateTime()
	assert.NoError(t, err)
	assert.Equal(t, 2024, dt.Year())
	assert.Equal(t, time.January, dt.Month())
	assert.Equal(t, 15, dt.Day())
	assert.Equal(t, 14, dt.Hour())
	assert.Equal(t, 30, dt.Minute())
}

func TestItem_DateTime_DateTimeWithTimezone(t *testing.T) {
	item := Item{
		Due: &Due{Date: "2024-01-15T14:30:00Z"},
	}

	dt, err := item.DateTime()
	assert.NoError(t, err)
	assert.Equal(t, 2024, dt.Year())
	assert.Equal(t, time.January, dt.Month())
	assert.Equal(t, 15, dt.Day())
	// Note: the time will be in local timezone after parsing
}

func TestItem_DateTime_NilDue(t *testing.T) {
	item := Item{
		Due: nil,
	}

	dt, err := item.DateTime()
	assert.NoError(t, err)
	assert.True(t, dt.IsZero())
}

func TestItem_DateTime_WithMicroseconds(t *testing.T) {
	item := Item{
		Due: &Due{Date: "2024-01-15T14:00:00.123456Z"},
	}

	dt, err := item.DateTime()
	assert.NoError(t, err)
	assert.Equal(t, 2024, dt.Year())
	assert.Equal(t, time.January, dt.Month())
	assert.Equal(t, 15, dt.Day())
	assert.Equal(t, 14, dt.Hour())
	assert.Equal(t, 0, dt.Minute())
}

func TestItem_DateTime_WithPositiveOffset(t *testing.T) {
	item := Item{
		Due: &Due{Date: "2024-01-15T10:30:00+05:30"},
	}

	dt, err := item.DateTime()
	assert.NoError(t, err)
	assert.Equal(t, 2024, dt.Year())
	assert.Equal(t, time.January, dt.Month())
	assert.Equal(t, 15, dt.Day())
	// Time is parsed in the specified timezone offset
	assert.Equal(t, 10, dt.Hour())
	assert.Equal(t, 30, dt.Minute())
}

func TestItem_DateTime_WithNegativeOffset(t *testing.T) {
	item := Item{
		Due: &Due{Date: "2024-01-15T10:30:00-08:00"},
	}

	dt, err := item.DateTime()
	assert.NoError(t, err)
	assert.Equal(t, 2024, dt.Year())
	assert.Equal(t, time.January, dt.Month())
	assert.Equal(t, 15, dt.Day())
	assert.Equal(t, 10, dt.Hour())
	assert.Equal(t, 30, dt.Minute())
}

func TestItem_DateTime_WithZeroOffset(t *testing.T) {
	item := Item{
		Due: &Due{Date: "2024-01-15T10:30:00+00:00"},
	}

	dt, err := item.DateTime()
	assert.NoError(t, err)
	assert.Equal(t, 2024, dt.Year())
	assert.Equal(t, time.January, dt.Month())
	assert.Equal(t, 15, dt.Day())
	assert.Equal(t, 10, dt.Hour())
	assert.Equal(t, 30, dt.Minute())
}

func TestItem_GetProjectID(t *testing.T) {
	item := makeItem("item1", "Test", "proj123")
	assert.Equal(t, "proj123", item.GetProjectID())
}

func TestItem_GetLabelNames(t *testing.T) {
	item := makeItem("item1", "Test", "proj1")
	item.LabelNames = []string{"urgent", "waiting"}

	labels := item.GetLabelNames()
	assert.Len(t, labels, 2)
	assert.Contains(t, labels, "urgent")
	assert.Contains(t, labels, "waiting")
}

func TestItem_GetLabelNames_Empty(t *testing.T) {
	item := makeItem("item1", "Test", "proj1")
	item.LabelNames = []string{}

	labels := item.GetLabelNames()
	assert.Len(t, labels, 0)
}

func TestItem_AddParam_AllFields(t *testing.T) {
	item := Item{
		BaseItem: BaseItem{
			HaveID:        HaveID{ID: "item1"},
			HaveProjectID: HaveProjectID{ProjectID: "proj1"},
			Content:       "Test task",
		},
		DateString:   "tomorrow",
		LabelNames:   []string{"urgent"},
		Priority:     2,
		AutoReminder: true,
		Due:          &Due{Date: "2024-01-15"},
	}

	param := item.AddParam().(map[string]interface{})

	assert.Equal(t, "Test task", param["content"])
	assert.Equal(t, "tomorrow", param["date_string"])
	assert.Equal(t, []string{"urgent"}, param["labels"])
	assert.Equal(t, 2, param["priority"])
	assert.Equal(t, "proj1", param["project_id"])
	assert.Equal(t, true, param["auto_reminder"])
	assert.NotNil(t, param["due"])
}

func TestItem_AddParam_MinimalFields(t *testing.T) {
	item := Item{
		BaseItem: BaseItem{
			HaveID:  HaveID{ID: "item1"},
			Content: "Test task",
		},
	}

	param := item.AddParam().(map[string]interface{})

	assert.Equal(t, "Test task", param["content"])
	assert.Nil(t, param["date_string"])
	assert.Nil(t, param["labels"])
	assert.Nil(t, param["priority"])
	assert.Nil(t, param["project_id"])
	assert.Equal(t, false, param["auto_reminder"])
}

func TestItem_AddParam_WithParentID(t *testing.T) {
	parentID := "parent123"
	item := Item{
		BaseItem: BaseItem{
			Content: "Child task",
		},
		HaveParentID: HaveParentID{ParentID: &parentID},
	}

	param := item.AddParam().(map[string]interface{})

	assert.Equal(t, "Child task", param["content"])
	assert.Equal(t, "parent123", param["parent_id"])
}

func TestItem_UpdateParam_WithID(t *testing.T) {
	item := Item{
		BaseItem: BaseItem{
			HaveID:  HaveID{ID: "item123"},
			Content: "Updated content",
		},
		Priority: 3,
	}

	param := item.UpdateParam().(map[string]interface{})

	assert.Equal(t, "item123", param["id"])
	assert.Equal(t, "Updated content", param["content"])
	assert.Equal(t, 3, param["priority"])
}

func TestItem_UpdateParam_NullDateString(t *testing.T) {
	item := Item{
		BaseItem: BaseItem{
			HaveID: HaveID{ID: "item123"},
		},
		DateString: "null",
	}

	param := item.UpdateParam().(map[string]interface{})

	// When date_string is "null", it should be set to empty string
	assert.Equal(t, "", param["date_string"])
}

func TestItem_MoveParam(t *testing.T) {
	item := &Item{
		BaseItem: BaseItem{
			HaveID: HaveID{ID: "item123"},
		},
	}

	param := item.MoveParam("proj456").(map[string]interface{})

	assert.Equal(t, "item123", param["id"])
	assert.Equal(t, "proj456", param["project_id"])
}

func TestGetContentTitle_WithLink(t *testing.T) {
	item := makeItem("1", "Check out [this link](https://example.com)", "proj1")
	title := GetContentTitle(item)
	assert.Equal(t, "Check out this link", title)
}

func TestGetContentTitle_MultipleLinks(t *testing.T) {
	item := makeItem("1", "[Link1](https://a.com) and [Link2](https://b.com)", "proj1")
	title := GetContentTitle(item)
	assert.Equal(t, "Link1 and Link2", title)
}

func TestGetContentTitle_NoLink(t *testing.T) {
	item := makeItem("1", "Plain text content", "proj1")
	title := GetContentTitle(item)
	assert.Equal(t, "Plain text content", title)
}

func TestGetContentURL_SingleLink(t *testing.T) {
	item := makeItem("1", "Check [this](https://example.com)", "proj1")
	urls := GetContentURL(item)
	assert.Len(t, urls, 1)
	assert.Equal(t, "https://example.com", urls[0])
}

func TestGetContentURL_MultipleLinks(t *testing.T) {
	item := makeItem("1", "[A](https://a.com) and [B](https://b.com)", "proj1")
	urls := GetContentURL(item)
	assert.Len(t, urls, 2)
	assert.Equal(t, "https://a.com", urls[0])
	assert.Equal(t, "https://b.com", urls[1])
}

func TestGetContentURL_NoLink(t *testing.T) {
	item := makeItem("1", "No links here", "proj1")
	urls := GetContentURL(item)
	assert.Len(t, urls, 0)
}

func TestHasURL_True(t *testing.T) {
	item := makeItem("1", "Has [link](https://example.com)", "proj1")
	assert.True(t, HasURL(item))
}

func TestHasURL_False(t *testing.T) {
	item := makeItem("1", "No links", "proj1")
	assert.False(t, HasURL(item))
}

func TestItems_Sort(t *testing.T) {
	items := Items{
		makeItem("c", "third", "proj1"),
		makeItem("a", "first", "proj1"),
		makeItem("b", "second", "proj1"),
	}

	sort.Sort(items)

	assert.Equal(t, "a", items[0].ID)
	assert.Equal(t, "b", items[1].ID)
	assert.Equal(t, "c", items[2].ID)
}

func TestItems_Len(t *testing.T) {
	items := Items{
		makeItem("1", "one", "proj1"),
		makeItem("2", "two", "proj1"),
	}

	assert.Equal(t, 2, items.Len())
}

func TestItems_At(t *testing.T) {
	items := Items{
		makeItem("item1", "first", "proj1"),
		makeItem("item2", "second", "proj1"),
	}

	assert.Equal(t, "item1", items.At(0).GetID())
	assert.Equal(t, "item2", items.At(1).GetID())
}

func TestItem_UnmarshalJSON(t *testing.T) {
	jsonData := `{
		"id": "item123",
		"content": "Test task",
		"project_id": "proj456",
		"parent_id": null,
		"section_id": "sect789",
		"priority": 2,
		"labels": ["urgent", "waiting"],
		"due": {
			"date": "2024-01-15",
			"string": "Jan 15",
			"lang": "en",
			"is_recurring": false
		},
		"checked": false,
		"is_deleted": false,
		"added_at": "2024-01-01T10:00:00Z",
		"collapsed": false,
		"all_day": true
	}`

	var item Item
	err := json.Unmarshal([]byte(jsonData), &item)

	assert.NoError(t, err)
	assert.Equal(t, "item123", item.ID)
	assert.Equal(t, "Test task", item.Content)
	assert.Equal(t, "proj456", item.ProjectID)
	assert.Nil(t, item.ParentID)
	assert.Equal(t, "sect789", item.SectionID)
	assert.Equal(t, 2, item.Priority)
	assert.Len(t, item.LabelNames, 2)
	assert.NotNil(t, item.Due)
	assert.Equal(t, "2024-01-15", item.Due.Date)
	assert.False(t, item.Checked)
	assert.True(t, item.AllDay)
}

func TestItem_UnmarshalJSON_WithParentID(t *testing.T) {
	jsonData := `{
		"id": "item123",
		"content": "Child task",
		"project_id": "proj456",
		"parent_id": "parent789"
	}`

	var item Item
	err := json.Unmarshal([]byte(jsonData), &item)

	assert.NoError(t, err)
	assert.NotNil(t, item.ParentID)
	assert.Equal(t, "parent789", *item.ParentID)
}

func TestDue_UnmarshalJSON(t *testing.T) {
	jsonData := `{
		"date": "2024-01-15T14:00:00",
		"timezone": "America/New_York",
		"is_recurring": true,
		"string": "every day at 2pm",
		"lang": "en"
	}`

	var due Due
	err := json.Unmarshal([]byte(jsonData), &due)

	assert.NoError(t, err)
	assert.Equal(t, "2024-01-15T14:00:00", due.Date)
	assert.Equal(t, "America/New_York", due.TimeZone)
	assert.True(t, due.IsRecurring)
	assert.Equal(t, "every day at 2pm", due.String)
	assert.Equal(t, "en", due.Lang)
}

func TestCompletedItem_DateTime(t *testing.T) {
	item := CompletedItem{
		CompletedData: "2024-01-15T10:30:00Z",
	}

	dt, err := item.DateTime()
	assert.NoError(t, err)
	assert.Equal(t, 2024, dt.Year())
	assert.Equal(t, time.January, dt.Month())
	assert.Equal(t, 15, dt.Day())
	assert.Equal(t, 10, dt.Hour())
	assert.Equal(t, 30, dt.Minute())
}

func TestCompletedItem_GetLabelNames(t *testing.T) {
	item := CompletedItem{}
	labels := item.GetLabelNames()
	assert.Len(t, labels, 0)
}

func TestCompletedItem_GetProjectID(t *testing.T) {
	item := CompletedItem{
		BaseItem: BaseItem{
			HaveProjectID: HaveProjectID{ProjectID: "proj123"},
		},
	}
	assert.Equal(t, "proj123", item.GetProjectID())
}

func TestItem_LabelsString(t *testing.T) {
	store := &Store{
		Labels: Labels{
			makeLabel("label1", "urgent"),
			makeLabel("label2", "waiting"),
		},
	}
	store.ConstructItemTree()

	item := makeItem("item1", "Test", "proj1")
	item.LabelNames = []string{"urgent", "waiting"}

	result := item.LabelsString(store)
	assert.Equal(t, "@urgent,@waiting", result)
}

func TestItem_LabelsString_Single(t *testing.T) {
	store := &Store{
		Labels: Labels{
			makeLabel("label1", "urgent"),
		},
	}
	store.ConstructItemTree()

	item := makeItem("item1", "Test", "proj1")
	item.LabelNames = []string{"urgent"}

	result := item.LabelsString(store)
	assert.Equal(t, "@urgent", result)
}
