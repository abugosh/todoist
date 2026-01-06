package todoist

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// loadFixture loads a JSON fixture from testdata directory
func loadFixture(t *testing.T, filename string) []byte {
	t.Helper()
	path := filepath.Join("testdata", filename)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("Failed to load fixture %s: %v", filename, err)
	}
	return data
}

// loadStoreFixture loads and unmarshals a sync response fixture into a Store
func loadStoreFixture(t *testing.T, filename string) *Store {
	t.Helper()
	data := loadFixture(t, filename)
	var store Store
	if err := json.Unmarshal(data, &store); err != nil {
		t.Fatalf("Failed to unmarshal fixture %s: %v", filename, err)
	}
	store.ConstructItemTree()
	return &store
}

// makeItem creates a test Item with common defaults
func makeItem(id, content, projectID string) Item {
	return Item{
		BaseItem: BaseItem{
			HaveID:        HaveID{ID: id},
			HaveProjectID: HaveProjectID{ProjectID: projectID},
			Content:       content,
		},
	}
}

// makeProject creates a test Project with common defaults
func makeProject(id, name string, parentID *string) Project {
	return Project{
		HaveID:       HaveID{ID: id},
		HaveParentID: HaveParentID{ParentID: parentID},
		Name:         name,
	}
}

// makeLabel creates a test Label with common defaults
func makeLabel(id, name string) Label {
	return Label{
		HaveID: HaveID{ID: id},
		Name:   name,
	}
}

// makeSection creates a test Section with common defaults
func makeSection(id, name, projectID string) Section {
	return Section{
		HaveID:        HaveID{ID: id},
		HaveProjectID: HaveProjectID{ProjectID: projectID},
		Name:          name,
	}
}

// strPtr returns a pointer to the given string
func strPtr(s string) *string {
	return &s
}
