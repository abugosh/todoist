package todoist

import (
	"encoding/json"
	"sort"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestLabels_GetIDByName_Found(t *testing.T) {
	labels := Labels{
		makeLabel("label1", "urgent"),
		makeLabel("label2", "waiting"),
		makeLabel("label3", "next-action"),
	}

	assert.Equal(t, "label1", labels.GetIDByName("urgent"))
	assert.Equal(t, "label2", labels.GetIDByName("waiting"))
	assert.Equal(t, "label3", labels.GetIDByName("next-action"))
}

func TestLabels_GetIDByName_NotFound(t *testing.T) {
	labels := Labels{
		makeLabel("label1", "urgent"),
	}

	assert.Equal(t, "", labels.GetIDByName("nonexistent"))
}

func TestLabels_GetIDByName_EmptyList(t *testing.T) {
	labels := Labels{}

	assert.Equal(t, "", labels.GetIDByName("anything"))
}

func TestLabels_Sort(t *testing.T) {
	labels := Labels{
		makeLabel("c", "third"),
		makeLabel("a", "first"),
		makeLabel("b", "second"),
	}

	sort.Sort(labels)

	assert.Equal(t, "a", labels[0].ID)
	assert.Equal(t, "b", labels[1].ID)
	assert.Equal(t, "c", labels[2].ID)
}

func TestLabels_Len(t *testing.T) {
	labels := Labels{
		makeLabel("1", "one"),
		makeLabel("2", "two"),
	}

	assert.Equal(t, 2, labels.Len())
}

func TestLabels_At(t *testing.T) {
	labels := Labels{
		makeLabel("label1", "first"),
		makeLabel("label2", "second"),
	}

	assert.Equal(t, "label1", labels.At(0).GetID())
	assert.Equal(t, "label2", labels.At(1).GetID())
}

func TestLabel_UnmarshalJSON(t *testing.T) {
	jsonData := `{
		"id": "label123",
		"name": "urgent",
		"color": "red",
		"is_deleted": false,
		"item_order": 5
	}`

	var label Label
	err := json.Unmarshal([]byte(jsonData), &label)

	assert.NoError(t, err)
	assert.Equal(t, "label123", label.ID)
	assert.Equal(t, "urgent", label.Name)
	assert.Equal(t, "red", label.Color)
	assert.False(t, label.IsDeleted)
	assert.Equal(t, 5, label.ItemOrder)
}

func TestLabel_MarshalJSON(t *testing.T) {
	label := Label{
		HaveID:    HaveID{ID: "label123"},
		Name:      "urgent",
		Color:     "red",
		IsDeleted: false,
		ItemOrder: 5,
	}

	data, err := json.Marshal(label)
	assert.NoError(t, err)

	var result map[string]interface{}
	err = json.Unmarshal(data, &result)
	assert.NoError(t, err)

	assert.Equal(t, "label123", result["id"])
	assert.Equal(t, "urgent", result["name"])
	assert.Equal(t, "red", result["color"])
}
