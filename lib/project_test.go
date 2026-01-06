package todoist

import (
	"encoding/json"
	"sort"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestProjects_GetIDByName_Found(t *testing.T) {
	projects := Projects{
		makeProject("proj1", "Inbox", nil),
		makeProject("proj2", "Work", nil),
		makeProject("proj3", "Personal", nil),
	}

	assert.Equal(t, "proj1", projects.GetIDByName("Inbox"))
	assert.Equal(t, "proj2", projects.GetIDByName("Work"))
	assert.Equal(t, "proj3", projects.GetIDByName("Personal"))
}

func TestProjects_GetIDByName_NotFound(t *testing.T) {
	projects := Projects{
		makeProject("proj1", "Inbox", nil),
	}

	assert.Equal(t, "", projects.GetIDByName("nonexistent"))
}

func TestProjects_GetIDByName_EmptyList(t *testing.T) {
	projects := Projects{}

	assert.Equal(t, "", projects.GetIDByName("anything"))
}

func TestProjects_GetIDsByName_ExactMatch(t *testing.T) {
	projects := Projects{
		makeProject("proj1", "Inbox", nil),
		makeProject("proj2", "Work", nil),
		makeProject("proj3", "Personal", nil),
	}

	// Not isAll - just match containing names
	ids := projects.GetIDsByName("Work", false)
	assert.Len(t, ids, 1)
	assert.Contains(t, ids, "proj2")
}

func TestProjects_GetIDsByName_PartialMatch(t *testing.T) {
	projects := Projects{
		makeProject("proj1", "Work Projects", nil),
		makeProject("proj2", "Personal Work", nil),
		makeProject("proj3", "Home", nil),
	}

	ids := projects.GetIDsByName("work", false)
	assert.Len(t, ids, 2)
	assert.Contains(t, ids, "proj1")
	assert.Contains(t, ids, "proj2")
}

func TestProjects_GetIDsByName_CaseInsensitive(t *testing.T) {
	projects := Projects{
		makeProject("proj1", "Work", nil),
	}

	ids := projects.GetIDsByName("WORK", false)
	assert.Len(t, ids, 1)
	assert.Contains(t, ids, "proj1")
}

func TestProjects_GetIDsByName_WithChildren(t *testing.T) {
	parentID := "proj1"
	grandparentID := "proj2"

	projects := Projects{
		makeProject("proj1", "Work", nil),
		makeProject("proj2", "Work Tasks", &parentID),
		makeProject("proj3", "Work Tasks Sub", &grandparentID),
		makeProject("proj4", "Personal", nil),
	}

	// isAll = true - should include children
	ids := projects.GetIDsByName("Work", true)

	// Should include proj1 (match), proj1 again (parent), proj2 (child), proj3 (grandchild)
	// and proj2 (also matches "Work"), proj2 again (parent), proj3 (child)
	assert.Contains(t, ids, "proj1")
	assert.Contains(t, ids, "proj2")
	assert.Contains(t, ids, "proj3")
}

func TestProjects_GetIDsByName_NoChildren(t *testing.T) {
	projects := Projects{
		makeProject("proj1", "Work", nil),
		makeProject("proj2", "Personal", nil),
	}

	// isAll = true but no children
	ids := projects.GetIDsByName("Work", true)
	assert.Contains(t, ids, "proj1")
}

func TestChildProjectIDs_NoChildren(t *testing.T) {
	projects := Projects{
		makeProject("proj1", "Work", nil),
		makeProject("proj2", "Personal", nil),
	}

	ids := childProjectIDs("proj1", projects)
	assert.Len(t, ids, 0)
}

func TestChildProjectIDs_DirectChildren(t *testing.T) {
	parentID := "proj1"
	projects := Projects{
		makeProject("proj1", "Work", nil),
		makeProject("proj2", "Work Tasks", &parentID),
		makeProject("proj3", "Work Notes", &parentID),
		makeProject("proj4", "Personal", nil),
	}

	ids := childProjectIDs("proj1", projects)
	assert.Len(t, ids, 2)
	assert.Contains(t, ids, "proj2")
	assert.Contains(t, ids, "proj3")
}

func TestChildProjectIDs_DeepNesting(t *testing.T) {
	parentID := "proj1"
	grandparentID := "proj2"

	projects := Projects{
		makeProject("proj1", "Level 0", nil),
		makeProject("proj2", "Level 1", &parentID),
		makeProject("proj3", "Level 2", &grandparentID),
	}

	ids := childProjectIDs("proj1", projects)
	assert.Len(t, ids, 2)
	assert.Contains(t, ids, "proj2")
	assert.Contains(t, ids, "proj3")
}

func TestProject_AddParam_AllFields(t *testing.T) {
	project := Project{
		HaveID:    HaveID{ID: "proj1"},
		Name:      "New Project",
		Color:     "blue",
		ItemOrder: 5,
	}

	param := project.AddParam().(map[string]interface{})

	assert.Equal(t, "New Project", param["name"])
	assert.Equal(t, "blue", param["color"])
	assert.Equal(t, 5, param["child_order"])
}

func TestProject_AddParam_MinimalFields(t *testing.T) {
	project := Project{
		HaveID: HaveID{ID: "proj1"},
		Name:   "New Project",
	}

	param := project.AddParam().(map[string]interface{})

	assert.Equal(t, "New Project", param["name"])
	assert.Nil(t, param["color"])
	assert.Nil(t, param["child_order"])
}

func TestProject_AddParam_NoName(t *testing.T) {
	project := Project{
		HaveID: HaveID{ID: "proj1"},
		Color:  "blue",
	}

	param := project.AddParam().(map[string]interface{})

	assert.Nil(t, param["name"])
	assert.Equal(t, "blue", param["color"])
}

func TestProjects_Sort(t *testing.T) {
	projects := Projects{
		makeProject("c", "third", nil),
		makeProject("a", "first", nil),
		makeProject("b", "second", nil),
	}

	sort.Sort(projects)

	assert.Equal(t, "a", projects[0].ID)
	assert.Equal(t, "b", projects[1].ID)
	assert.Equal(t, "c", projects[2].ID)
}

func TestProjects_Len(t *testing.T) {
	projects := Projects{
		makeProject("1", "one", nil),
		makeProject("2", "two", nil),
	}

	assert.Equal(t, 2, projects.Len())
}

func TestProjects_At(t *testing.T) {
	projects := Projects{
		makeProject("proj1", "first", nil),
		makeProject("proj2", "second", nil),
	}

	assert.Equal(t, "proj1", projects.At(0).GetID())
	assert.Equal(t, "proj2", projects.At(1).GetID())
}

func TestProject_UnmarshalJSON(t *testing.T) {
	jsonData := `{
		"id": "proj123",
		"name": "Work",
		"parent_id": null,
		"inbox_project": false,
		"collapsed": false,
		"color": "blue",
		"is_archived": false,
		"is_deleted": false,
		"item_order": 5,
		"view_style": "list",
		"is_shared": true
	}`

	var project Project
	err := json.Unmarshal([]byte(jsonData), &project)

	assert.NoError(t, err)
	assert.Equal(t, "proj123", project.ID)
	assert.Equal(t, "Work", project.Name)
	assert.Nil(t, project.ParentID)
	assert.False(t, project.InboxProject)
	assert.Equal(t, "blue", project.Color)
	assert.Equal(t, 5, project.ItemOrder)
	assert.Equal(t, "list", project.ViewStyle)
	assert.True(t, project.IsShared)
}

func TestProject_UnmarshalJSON_WithParentID(t *testing.T) {
	jsonData := `{
		"id": "proj123",
		"name": "Sub Project",
		"parent_id": "parent456"
	}`

	var project Project
	err := json.Unmarshal([]byte(jsonData), &project)

	assert.NoError(t, err)
	assert.NotNil(t, project.ParentID)
	assert.Equal(t, "parent456", *project.ParentID)
}

func TestProject_GetID(t *testing.T) {
	project := makeProject("proj123", "Test", nil)
	assert.Equal(t, "proj123", project.GetID())
}

func TestProject_GetParentID_HasParent(t *testing.T) {
	parentID := "parent123"
	project := makeProject("proj1", "Child", &parentID)

	id, err := project.GetParentID()
	assert.NoError(t, err)
	assert.Equal(t, "parent123", id)
}

func TestProject_GetParentID_NoParent(t *testing.T) {
	project := makeProject("proj1", "Root", nil)

	id, err := project.GetParentID()
	assert.Error(t, err)
	assert.Equal(t, "", id)
}
