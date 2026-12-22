package checklist

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUpdateTemplate_RenameAndReplaceItems(t *testing.T) {
	svc := setupChecklistTestService(t)
	original, err := svc.CreateTemplate("old", []string{"a", "b"})
	require.NoError(t, err)
	run, err := svc.StartRun("old")
	require.NoError(t, err)

	newName := "new"
	updated, err := svc.UpdateTemplate("old", &newName, []string{"x", "y", "z"})
	require.NoError(t, err)
	assert.Equal(t, original.ID, updated.ID)
	assert.Equal(t, "new", updated.Name)
	require.Len(t, updated.Items, 3)
	for i, want := range []string{"x", "y", "z"} {
		assert.Equal(t, i, updated.Items[i].Position)
		assert.Equal(t, want, updated.Items[i].Text)
		assert.Equal(t, original.ID, updated.Items[i].TemplateID)
	}

	_, err = svc.GetTemplate("old")
	assert.Error(t, err)
	stored, err := svc.GetTemplate(updated.ID)
	require.NoError(t, err)
	assert.Equal(t, updated.Name, stored.Name)
	assert.Equal(t, updated.Items, stored.Items)

	// Runs are historical snapshots: renaming/replacing the template does not
	// rewrite their denormalized name or item text.
	snapshot, err := svc.GetRunStatus(run.ID)
	require.NoError(t, err)
	assert.Equal(t, "old", snapshot.TemplateName)
	require.Len(t, snapshot.Items, 2)
	assert.Equal(t, "a", snapshot.Items[0].Text)
	assert.Equal(t, "b", snapshot.Items[1].Text)
}

func TestUpdateTemplate_RenameOnlyPreservesItems(t *testing.T) {
	svc := setupChecklistTestService(t)
	original, err := svc.CreateTemplate("old", []string{"a"})
	require.NoError(t, err)
	newName := "new"

	updated, err := svc.UpdateTemplate(original.ID, &newName, nil)
	require.NoError(t, err)
	assert.Equal(t, original.Items, updated.Items)
}

func TestUpdateTemplate_ValidationAndDuplicateName(t *testing.T) {
	svc := setupChecklistTestService(t)
	foo, err := svc.CreateTemplate("foo", []string{"a"})
	require.NoError(t, err)
	_, err = svc.CreateTemplate("bar", []string{"b"})
	require.NoError(t, err)

	duplicate := "bar"
	_, err = svc.UpdateTemplate("foo", &duplicate, nil)
	assert.ErrorContains(t, err, `checklist template "bar" already exists`)
	emptyName := ""
	_, err = svc.UpdateTemplate("foo", &emptyName, nil)
	assert.ErrorContains(t, err, "template name cannot be empty")
	_, err = svc.UpdateTemplate("foo", nil, []string{})
	assert.ErrorContains(t, err, "at least one item required")

	unchanged, getErr := svc.GetTemplate(foo.ID)
	require.NoError(t, getErr)
	assert.Equal(t, "foo", unchanged.Name)
	assert.Equal(t, []TemplateItem{foo.Items[0]}, unchanged.Items)
}
