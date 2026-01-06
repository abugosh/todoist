package todoist

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewCommand_GeneratesUUID(t *testing.T) {
	cmd := NewCommand("item_add", map[string]interface{}{"content": "test"})

	assert.NotEmpty(t, cmd.UUID)
	// UUID v4 format: xxxxxxxx-xxxx-4xxx-yxxx-xxxxxxxxxxxx
	assert.Len(t, cmd.UUID, 36)
	assert.Equal(t, '-', rune(cmd.UUID[8]))
	assert.Equal(t, '-', rune(cmd.UUID[13]))
	assert.Equal(t, '-', rune(cmd.UUID[18]))
	assert.Equal(t, '-', rune(cmd.UUID[23]))
}

func TestNewCommand_GeneratesTempID(t *testing.T) {
	cmd := NewCommand("item_add", map[string]interface{}{"content": "test"})

	assert.NotEmpty(t, cmd.TempID)
	assert.Len(t, cmd.TempID, 36)
}

func TestNewCommand_SetsType(t *testing.T) {
	cmd := NewCommand("item_add", map[string]interface{}{"content": "test"})
	assert.Equal(t, "item_add", cmd.Type)

	cmd2 := NewCommand("item_update", map[string]interface{}{"id": "123"})
	assert.Equal(t, "item_update", cmd2.Type)

	cmd3 := NewCommand("item_complete", map[string]interface{}{"id": "123"})
	assert.Equal(t, "item_complete", cmd3.Type)
}

func TestNewCommand_SetsArgs(t *testing.T) {
	args := map[string]interface{}{
		"content":    "Test task",
		"project_id": "proj123",
		"priority":   2,
	}

	cmd := NewCommand("item_add", args)

	argsMap := cmd.Args.(map[string]interface{})
	assert.Equal(t, "Test task", argsMap["content"])
	assert.Equal(t, "proj123", argsMap["project_id"])
	assert.Equal(t, 2, argsMap["priority"])
}

func TestNewCommand_UniqueUUIDs(t *testing.T) {
	cmd1 := NewCommand("item_add", map[string]interface{}{})
	cmd2 := NewCommand("item_add", map[string]interface{}{})

	assert.NotEqual(t, cmd1.UUID, cmd2.UUID)
	assert.NotEqual(t, cmd1.TempID, cmd2.TempID)
}

func TestCommand_MarshalJSON(t *testing.T) {
	cmd := Command{
		UUID:   "test-uuid-1234",
		TempID: "test-tempid-5678",
		Type:   "item_add",
		Args: map[string]interface{}{
			"content": "Test task",
		},
	}

	data, err := json.Marshal(cmd)
	assert.NoError(t, err)

	var result map[string]interface{}
	err = json.Unmarshal(data, &result)
	assert.NoError(t, err)

	assert.Equal(t, "test-uuid-1234", result["uuid"])
	assert.Equal(t, "test-tempid-5678", result["temp_id"])
	assert.Equal(t, "item_add", result["type"])
	assert.NotNil(t, result["args"])
}

func TestCommands_UrlValues_SingleCommand(t *testing.T) {
	commands := Commands{
		Command{
			UUID:   "uuid1",
			TempID: "tempid1",
			Type:   "item_add",
			Args:   map[string]interface{}{"content": "test"},
		},
	}

	values := commands.UrlValues()

	assert.NotEmpty(t, values.Get("commands"))

	// Verify it's valid JSON array
	var parsed []map[string]interface{}
	err := json.Unmarshal([]byte(values.Get("commands")), &parsed)
	assert.NoError(t, err)
	assert.Len(t, parsed, 1)
	assert.Equal(t, "uuid1", parsed[0]["uuid"])
	assert.Equal(t, "item_add", parsed[0]["type"])
}

func TestCommands_UrlValues_MultipleCommands(t *testing.T) {
	commands := Commands{
		Command{UUID: "uuid1", TempID: "tempid1", Type: "item_add", Args: map[string]interface{}{}},
		Command{UUID: "uuid2", TempID: "tempid2", Type: "item_complete", Args: map[string]interface{}{}},
		Command{UUID: "uuid3", TempID: "tempid3", Type: "item_delete", Args: map[string]interface{}{}},
	}

	values := commands.UrlValues()

	var parsed []map[string]interface{}
	err := json.Unmarshal([]byte(values.Get("commands")), &parsed)
	assert.NoError(t, err)
	assert.Len(t, parsed, 3)
	assert.Equal(t, "uuid1", parsed[0]["uuid"])
	assert.Equal(t, "uuid2", parsed[1]["uuid"])
	assert.Equal(t, "uuid3", parsed[2]["uuid"])
}

func TestCommands_UrlValues_EmptyCommands(t *testing.T) {
	commands := Commands{}

	values := commands.UrlValues()

	// Empty array should still be valid JSON
	assert.Equal(t, "[]", values.Get("commands"))
}

func TestCommands_UrlValues_JSONFormat(t *testing.T) {
	item := Item{
		BaseItem: BaseItem{
			HaveID:        HaveID{ID: "item1"},
			HaveProjectID: HaveProjectID{ProjectID: "proj1"},
			Content:       "Test with special chars: \"quotes\" & <brackets>",
		},
		Priority: 2,
	}

	commands := Commands{
		NewCommand("item_add", item.AddParam()),
	}

	values := commands.UrlValues()

	// Should be properly JSON encoded
	var parsed []map[string]interface{}
	err := json.Unmarshal([]byte(values.Get("commands")), &parsed)
	assert.NoError(t, err)

	args := parsed[0]["args"].(map[string]interface{})
	assert.Equal(t, "Test with special chars: \"quotes\" & <brackets>", args["content"])
}
