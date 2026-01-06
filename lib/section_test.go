package todoist

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSection_UnmarshalJSON(t *testing.T) {
	jsonData := `{
		"id": "sect123",
		"project_id": "proj456",
		"name": "Today",
		"collapsed": false,
		"is_archived": false,
		"is_deleted": false,
		"section_order": 5
	}`

	var section Section
	err := json.Unmarshal([]byte(jsonData), &section)

	assert.NoError(t, err)
	assert.Equal(t, "sect123", section.ID)
	assert.Equal(t, "proj456", section.ProjectID)
	assert.Equal(t, "Today", section.Name)
	assert.False(t, section.Collapsed)
	assert.False(t, section.IsArchived)
	assert.False(t, section.IsDeleted)
	assert.Equal(t, 5, section.SectionOrder)
}

func TestSection_MarshalJSON(t *testing.T) {
	section := Section{
		HaveID:        HaveID{ID: "sect123"},
		HaveProjectID: HaveProjectID{ProjectID: "proj456"},
		Name:          "Today",
		Collapsed:     true,
		IsArchived:    false,
		IsDeleted:     false,
		SectionOrder:  3,
	}

	data, err := json.Marshal(section)
	assert.NoError(t, err)

	var result map[string]interface{}
	err = json.Unmarshal(data, &result)
	assert.NoError(t, err)

	assert.Equal(t, "sect123", result["id"])
	assert.Equal(t, "proj456", result["project_id"])
	assert.Equal(t, "Today", result["name"])
	assert.Equal(t, true, result["collapsed"])
}

func TestSection_GetID(t *testing.T) {
	section := makeSection("sect123", "Today", "proj456")
	assert.Equal(t, "sect123", section.GetID())
}

func TestSection_GetProjectID(t *testing.T) {
	section := makeSection("sect123", "Today", "proj456")
	assert.Equal(t, "proj456", section.GetProjectID())
}
