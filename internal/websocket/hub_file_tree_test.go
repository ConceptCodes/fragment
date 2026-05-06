package websocket

import (
	"errors"
	"testing"

	"github.com/conceptcodes/fragment-go/internal/models"
	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
)

type fakeFileTreeRepo struct {
	nodes   map[string]*models.FileTreeNode
	deleted []string
}

func newFakeFileTreeRepo() *fakeFileTreeRepo {
	return &fakeFileTreeRepo{nodes: make(map[string]*models.FileTreeNode)}
}

func (r *fakeFileTreeRepo) Create(node *models.FileTreeNode) error {
	copyNode := *node
	r.nodes[node.Path] = &copyNode
	return nil
}

func (r *fakeFileTreeRepo) Update(node *models.FileTreeNode) error {
	copyNode := *node
	r.nodes[node.Path] = &copyNode
	return nil
}

func (r *fakeFileTreeRepo) Delete(sessionID, path string) error {
	r.deleted = append(r.deleted, path)
	delete(r.nodes, path)
	return nil
}

func (r *fakeFileTreeRepo) FindBySessionID(sessionID string) ([]models.FileTreeNode, error) {
	nodes := make([]models.FileTreeNode, 0, len(r.nodes))
	for _, node := range r.nodes {
		nodes = append(nodes, *node)
	}
	return nodes, nil
}

func (r *fakeFileTreeRepo) FindByPath(sessionID, path string) (*models.FileTreeNode, error) {
	node, ok := r.nodes[path]
	if !ok {
		return nil, errors.New("not found")
	}
	copyNode := *node
	return &copyNode, nil
}

func (r *fakeFileTreeRepo) FindByParentPath(sessionID, parentPath string) ([]models.FileTreeNode, error) {
	var nodes []models.FileTreeNode
	for _, node := range r.nodes {
		if node.ParentPath == parentPath {
			nodes = append(nodes, *node)
		}
	}
	return nodes, nil
}

func TestHubPersistFileTreeNestedPayload(t *testing.T) {
	logger := zerolog.Nop()
	hub := NewHub(&logger, nil)
	repo := newFakeFileTreeRepo()
	hub.fileTreeRepo = repo

	client := &Client{SessionID: "session-1", Username: "alice"}

	hub.persistFileTree(client, map[string]interface{}{
		"data": map[string]interface{}{
			"action":      "create",
			"path":        "project/helpers.ts",
			"name":        "helpers.ts",
			"parent_path": "project",
			"is_folder":   false,
			"content":     "export const value = 1;",
		},
	})

	node := repo.nodes["project/helpers.ts"]
	assert.NotNil(t, node)
	assert.Equal(t, "session-1", node.SessionID)
	assert.Equal(t, "helpers.ts", node.Name)
	assert.Equal(t, "project", node.ParentPath)
	assert.False(t, node.IsFolder)
	assert.Equal(t, "export const value = 1;", node.Content)
	assert.Equal(t, "alice", node.CreatedBy)

	hub.persistFileTree(client, map[string]interface{}{
		"data": map[string]interface{}{
			"action":  "update",
			"path":    "project/helpers.ts",
			"content": "export const value = 2;",
		},
	})

	assert.Equal(t, "export const value = 2;", repo.nodes["project/helpers.ts"].Content)

	hub.persistFileTree(client, map[string]interface{}{
		"data": map[string]interface{}{
			"action": "delete",
			"path":   "project/helpers.ts",
		},
	})

	assert.Equal(t, []string{"project/helpers.ts"}, repo.deleted)
}
