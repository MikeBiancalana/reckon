package checklist

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGetTemplate_NotFoundUsesSentinel(t *testing.T) {
	svc := setupChecklistTestService(t)
	tpl, err := svc.GetTemplate("missing")
	assert.Nil(t, tpl)
	require.Error(t, err)
	assert.True(t, errors.Is(err, ErrTemplateNotFound), "error should wrap ErrTemplateNotFound: %v", err)
	assert.Equal(t, `checklist template "missing" not found`, err.Error())
}

func TestGetTemplate_UnexpectedLookupFailureIsNotNotFound(t *testing.T) {
	svc := setupChecklistTestService(t)
	_, err := svc.CreateTemplate("foo", []string{"item"})
	require.NoError(t, err)
	_, err = svc.repo.db.DB().Exec("DROP TABLE checklist_template_items")
	require.NoError(t, err)

	tpl, err := svc.GetTemplate("foo")
	assert.Nil(t, tpl)
	require.Error(t, err)
	assert.False(t, errors.Is(err, ErrTemplateNotFound), "database failure was misreported as not found: %v", err)
	assert.Contains(t, err.Error(), "failed to query template items")
	assert.NotContains(t, err.Error(), "not found")
}

func TestTemplateNameIDCollision_IsAmbiguousAndDeleteByIDIsDirect(t *testing.T) {
	svc := setupChecklistTestService(t)
	first, err := svc.CreateTemplate("first", []string{"first item"})
	require.NoError(t, err)
	shadow, err := svc.CreateTemplate(first.ID, []string{"shadow item"})
	require.NoError(t, err)

	_, err = svc.GetTemplate(first.ID)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "ambiguous")
	assert.Contains(t, err.Error(), first.Name)
	assert.Contains(t, err.Error(), shadow.Name)
	assert.Contains(t, err.Error(), first.ID)
	assert.Contains(t, err.Error(), shadow.ID)

	err = svc.DeleteTemplate(first.ID)
	require.Error(t, err, "ambiguous delete must not choose a template")
	templates, listErr := svc.ListTemplates()
	require.NoError(t, listErr)
	assert.Len(t, templates, 2, "ambiguous delete removed a template")

	// Once a caller has an immutable ID, deletion must not resolve that ID a
	// second time as the shadow template's name.
	require.NoError(t, svc.DeleteTemplateByID(first.ID))
	templates, listErr = svc.ListTemplates()
	require.NoError(t, listErr)
	require.Len(t, templates, 1)
	assert.Equal(t, shadow.ID, templates[0].ID)
}
