package todoist

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestHaveID_GetID(t *testing.T) {
	h := HaveID{ID: "test123"}
	assert.Equal(t, "test123", h.GetID())
}

func TestHaveID_GetID_Empty(t *testing.T) {
	h := HaveID{}
	assert.Equal(t, "", h.GetID())
}

func TestHaveIndent_GetIndent(t *testing.T) {
	h := HaveIndent{Indent: 3}
	assert.Equal(t, 3, h.GetIndent())
}

func TestHaveIndent_GetIndent_Zero(t *testing.T) {
	h := HaveIndent{}
	assert.Equal(t, 0, h.GetIndent())
}

func TestHaveProjectID_GetProjectID(t *testing.T) {
	h := HaveProjectID{ProjectID: "proj123"}
	assert.Equal(t, "proj123", h.GetProjectID())
}

func TestHaveParentID_GetParentID_HasValue(t *testing.T) {
	parentID := "parent123"
	h := HaveParentID{ParentID: &parentID}

	id, err := h.GetParentID()
	assert.NoError(t, err)
	assert.Equal(t, "parent123", id)
}

func TestHaveParentID_GetParentID_NilValue(t *testing.T) {
	h := HaveParentID{ParentID: nil}

	id, err := h.GetParentID()
	assert.Error(t, err)
	assert.Equal(t, "", id)
	assert.Contains(t, err.Error(), "Parent ID is null")
}

func TestSearchProjectParents_NoParent(t *testing.T) {
	store := &Store{
		Projects: Projects{
			makeProject("proj1", "Root", nil),
		},
	}
	store.ConstructItemTree()

	project := store.FindProject("proj1")
	parents := SearchProjectParents(store, project)

	assert.Len(t, parents, 0)
}

func TestSearchProjectParents_OneLevel(t *testing.T) {
	parentID := "proj1"
	store := &Store{
		Projects: Projects{
			makeProject("proj1", "Parent", nil),
			makeProject("proj2", "Child", &parentID),
		},
	}
	store.ConstructItemTree()

	child := store.FindProject("proj2")
	parents := SearchProjectParents(store, child)

	assert.Len(t, parents, 1)
	assert.Equal(t, "proj1", parents[0].ID)
}

func TestSearchProjectParents_MultipleLevels(t *testing.T) {
	grandparentID := "proj1"
	parentID := "proj2"
	store := &Store{
		Projects: Projects{
			makeProject("proj1", "Grandparent", nil),
			makeProject("proj2", "Parent", &grandparentID),
			makeProject("proj3", "Child", &parentID),
		},
	}
	store.ConstructItemTree()

	child := store.FindProject("proj3")
	parents := SearchProjectParents(store, child)

	assert.Len(t, parents, 2)
	// Parents are returned in order from root to immediate parent
	assert.Equal(t, "proj1", parents[0].ID)
	assert.Equal(t, "proj2", parents[1].ID)
}

func TestSearchItemParents_NoParent(t *testing.T) {
	store := &Store{
		Items: Items{
			makeItem("item1", "Root Item", "proj1"),
		},
	}
	store.ConstructItemTree()

	item := store.FindItem("item1")
	parents := SearchItemParents(store, item)

	assert.Len(t, parents, 0)
}

func TestSearchItemParents_OneLevel(t *testing.T) {
	parentID := "item1"
	item1 := makeItem("item1", "Parent Item", "proj1")
	item2 := makeItem("item2", "Child Item", "proj1")
	item2.ParentID = &parentID

	store := &Store{
		Items: Items{item1, item2},
	}
	store.ConstructItemTree()

	child := store.FindItem("item2")
	parents := SearchItemParents(store, child)

	assert.Len(t, parents, 1)
	assert.Equal(t, "item1", parents[0].ID)
}

func TestSearchItemParents_MultipleLevels(t *testing.T) {
	grandparentID := "item1"
	parentID := "item2"

	item1 := makeItem("item1", "Grandparent", "proj1")
	item2 := makeItem("item2", "Parent", "proj1")
	item2.ParentID = &grandparentID
	item3 := makeItem("item3", "Child", "proj1")
	item3.ParentID = &parentID

	store := &Store{
		Items: Items{item1, item2, item3},
	}
	store.ConstructItemTree()

	child := store.FindItem("item3")
	parents := SearchItemParents(store, child)

	assert.Len(t, parents, 2)
	// Parents are returned in order from root to immediate parent
	assert.Equal(t, "item1", parents[0].ID)
	assert.Equal(t, "item2", parents[1].ID)
}
