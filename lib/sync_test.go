package todoist

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestStore_ConstructItemTree_Empty(t *testing.T) {
	store := &Store{
		Items:    Items{},
		Projects: Projects{},
		Labels:   Labels{},
		Sections: Sections{},
	}

	store.ConstructItemTree()

	assert.NotNil(t, store.ItemMap)
	assert.NotNil(t, store.ProjectMap)
	assert.NotNil(t, store.LabelMap)
	assert.NotNil(t, store.SectionMap)
	assert.Len(t, store.ItemMap, 0)
	assert.Len(t, store.ProjectMap, 0)
}

func TestStore_ConstructItemTree_FlatItems(t *testing.T) {
	store := &Store{
		Items: Items{
			makeItem("item1", "First", "proj1"),
			makeItem("item2", "Second", "proj1"),
			makeItem("item3", "Third", "proj1"),
		},
		Projects: Projects{
			makeProject("proj1", "Inbox", nil),
		},
	}

	store.ConstructItemTree()

	// All items should be accessible via map
	assert.Len(t, store.ItemMap, 3)
	assert.NotNil(t, store.FindItem("item1"))
	assert.NotNil(t, store.FindItem("item2"))
	assert.NotNil(t, store.FindItem("item3"))

	// Root item should be set
	assert.NotNil(t, store.RootItem)

	// Root should have siblings (all items are flat, no parent)
	// One item is root, others are siblings
}

func TestStore_ConstructItemTree_NestedItems(t *testing.T) {
	parentID := "item1"
	item1 := makeItem("item1", "Parent", "proj1")
	item2 := makeItem("item2", "Child", "proj1")
	item2.ParentID = &parentID

	store := &Store{
		Items:    Items{item1, item2},
		Projects: Projects{makeProject("proj1", "Inbox", nil)},
	}

	store.ConstructItemTree()

	parent := store.FindItem("item1")
	assert.NotNil(t, parent)
	assert.NotNil(t, parent.ChildItem)
	assert.Equal(t, "item2", parent.ChildItem.ID)
}

func TestStore_ConstructItemTree_DeepHierarchy(t *testing.T) {
	store := loadStoreFixture(t, "sync_deep_hierarchy.json")

	// Verify items are loaded
	assert.Len(t, store.Items, 5)

	// Verify tree structure
	root1 := store.FindItem("item_root1")
	assert.NotNil(t, root1)
	assert.NotNil(t, root1.ChildItem)
	assert.Equal(t, "item_child1", root1.ChildItem.ID)

	// Check grandchild
	child1 := store.FindItem("item_child1")
	assert.NotNil(t, child1.ChildItem)
	assert.Equal(t, "item_grandchild1", child1.ChildItem.ID)

	// Check sibling chain
	assert.NotNil(t, root1.ChildItem.BrotherItem)
	assert.Equal(t, "item_child2", root1.ChildItem.BrotherItem.ID)
}

func TestStore_ConstructItemTree_SiblingChains(t *testing.T) {
	store := &Store{
		Items: Items{
			makeItem("item1", "First", "proj1"),
			makeItem("item2", "Second", "proj1"),
			makeItem("item3", "Third", "proj1"),
		},
		Projects: Projects{
			makeProject("proj1", "Inbox", nil),
		},
	}

	store.ConstructItemTree()

	// Root item should exist
	assert.NotNil(t, store.RootItem)

	// Count siblings in the chain
	count := 0
	current := store.RootItem
	for current != nil {
		count++
		current = current.BrotherItem
	}
	assert.Equal(t, 3, count)
}

func TestStore_ConstructItemTree_ProjectHierarchy(t *testing.T) {
	parentID := "proj1"
	store := &Store{
		Projects: Projects{
			makeProject("proj1", "Parent", nil),
			makeProject("proj2", "Child", &parentID),
		},
	}

	store.ConstructItemTree()

	parent := store.FindProject("proj1")
	assert.NotNil(t, parent)
	assert.NotNil(t, parent.ChildProject)
	assert.Equal(t, "proj2", parent.ChildProject.ID)
}

func TestStore_ConstructItemTree_ProjectSiblings(t *testing.T) {
	store := &Store{
		Projects: Projects{
			makeProject("proj1", "First", nil),
			makeProject("proj2", "Second", nil),
			makeProject("proj3", "Third", nil),
		},
	}

	store.ConstructItemTree()

	// Root project should exist
	assert.NotNil(t, store.RootProject)

	// Count siblings
	count := 0
	current := store.RootProject
	for current != nil {
		count++
		current = current.BrotherProject
	}
	assert.Equal(t, 3, count)
}

func TestStore_ConstructItemTree_MapsPopulated(t *testing.T) {
	store := loadStoreFixture(t, "sync_response.json")

	// Verify all maps are populated
	assert.Len(t, store.ItemMap, 4)
	assert.Len(t, store.ProjectMap, 3)
	assert.Len(t, store.LabelMap, 3)
	assert.Len(t, store.SectionMap, 2)

	// Verify map lookups work
	assert.NotNil(t, store.ItemMap["item1"])
	assert.NotNil(t, store.ProjectMap["proj1"])
	assert.NotNil(t, store.LabelMap["label1"])
	assert.NotNil(t, store.SectionMap["sect1"])
}

func TestStore_ConstructItemTree_ResetsState(t *testing.T) {
	// First construction
	store := &Store{
		Items: Items{
			makeItem("item1", "First", "proj1"),
		},
		Projects: Projects{
			makeProject("proj1", "Inbox", nil),
		},
	}
	store.ConstructItemTree()

	// Modify items
	store.Items = Items{
		makeItem("item2", "New", "proj1"),
	}

	// Reconstruct
	store.ConstructItemTree()

	// Old item should not be in map
	assert.Nil(t, store.FindItem("item1"))
	// New item should be in map
	assert.NotNil(t, store.FindItem("item2"))
}

func TestStore_FindItem_Exists(t *testing.T) {
	store := loadStoreFixture(t, "sync_response.json")

	item := store.FindItem("item1")
	assert.NotNil(t, item)
	assert.Equal(t, "item1", item.ID)
	assert.Contains(t, item.Content, "Root task")
}

func TestStore_FindItem_NotExists(t *testing.T) {
	store := loadStoreFixture(t, "sync_response.json")

	item := store.FindItem("nonexistent")
	assert.Nil(t, item)
}

func TestStore_FindProject_Exists(t *testing.T) {
	store := loadStoreFixture(t, "sync_response.json")

	project := store.FindProject("proj1")
	assert.NotNil(t, project)
	assert.Equal(t, "Inbox", project.Name)
}

func TestStore_FindProject_NotExists(t *testing.T) {
	store := loadStoreFixture(t, "sync_response.json")

	project := store.FindProject("nonexistent")
	assert.Nil(t, project)
}

func TestStore_FindLabel_Exists(t *testing.T) {
	store := loadStoreFixture(t, "sync_response.json")

	label := store.FindLabel("label1")
	assert.NotNil(t, label)
	assert.Equal(t, "urgent", label.Name)
}

func TestStore_FindLabel_NotExists(t *testing.T) {
	store := loadStoreFixture(t, "sync_response.json")

	label := store.FindLabel("nonexistent")
	assert.Nil(t, label)
}

func TestStore_FindSection_Exists(t *testing.T) {
	store := loadStoreFixture(t, "sync_response.json")

	section := store.FindSection("sect1")
	assert.NotNil(t, section)
	assert.Equal(t, "Today", section.Name)
}

func TestStore_FindSection_NotExists(t *testing.T) {
	store := loadStoreFixture(t, "sync_response.json")

	section := store.FindSection("nonexistent")
	assert.Nil(t, section)
}

func TestStore_UnmarshalSyncResponse(t *testing.T) {
	store := loadStoreFixture(t, "sync_response.json")

	// Verify sync token
	assert.Equal(t, "test_sync_token_12345", store.SyncToken)
	assert.True(t, store.FullSync)

	// Verify user data
	assert.Equal(t, "user123", store.User.ID)
	assert.Equal(t, "test@example.com", store.User.Email)

	// Verify collections
	assert.Len(t, store.Items, 4)
	assert.Len(t, store.Projects, 3)
	assert.Len(t, store.Labels, 3)
	assert.Len(t, store.Sections, 2)
}

func TestStore_TreeTraversal_Items(t *testing.T) {
	store := loadStoreFixture(t, "sync_deep_hierarchy.json")

	// Verify parent-child relationships via map lookup
	root := store.FindItem("item_root1")
	assert.NotNil(t, root)

	// Child chain from root
	child1 := root.ChildItem
	assert.NotNil(t, child1)
	assert.Equal(t, "item_child1", child1.ID)

	// Grandchild
	grandchild := child1.ChildItem
	assert.NotNil(t, grandchild)
	assert.Equal(t, "item_grandchild1", grandchild.ID)

	// Sibling of child1
	child2 := child1.BrotherItem
	assert.NotNil(t, child2)
	assert.Equal(t, "item_child2", child2.ID)

	// Verify all items accessible via map
	assert.NotNil(t, store.FindItem("item_root1"))
	assert.NotNil(t, store.FindItem("item_root2"))
	assert.NotNil(t, store.FindItem("item_child1"))
	assert.NotNil(t, store.FindItem("item_child2"))
	assert.NotNil(t, store.FindItem("item_grandchild1"))
}

func TestStore_TreeTraversal_Projects(t *testing.T) {
	store := loadStoreFixture(t, "sync_deep_hierarchy.json")

	// Collect all projects via tree traversal
	var collectProjects func(*Project) []string
	collectProjects = func(project *Project) []string {
		if project == nil {
			return nil
		}
		result := []string{project.ID}
		result = append(result, collectProjects(project.ChildProject)...)
		result = append(result, collectProjects(project.BrotherProject)...)
		return result
	}

	ids := collectProjects(store.RootProject)
	assert.Len(t, ids, 5)
	assert.Contains(t, ids, "proj_root")
	assert.Contains(t, ids, "proj_l1")
	assert.Contains(t, ids, "proj_l2")
	assert.Contains(t, ids, "proj_l3")
	assert.Contains(t, ids, "proj_l1_sibling")
}

func TestStore_EmptyFixture(t *testing.T) {
	store := loadStoreFixture(t, "sync_empty.json")

	assert.Len(t, store.Items, 0)
	assert.Len(t, store.Projects, 0)
	assert.Len(t, store.Labels, 0)
	assert.Len(t, store.Sections, 0)

	// Maps should still be initialized
	assert.NotNil(t, store.ItemMap)
	assert.NotNil(t, store.ProjectMap)
}
