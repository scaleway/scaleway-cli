package fetch_test

import (
	"context"
	"testing"

	"github.com/scaleway/scaleway-cli/v2/internal/fetch"
	"github.com/scaleway/scaleway-sdk-go/scw"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// optionsDeleter is a zone fetcher and deleter recording the delete options it
// is called with.
type optionsDeleter struct {
	gotOptions *fetch.DeleteOptions
}

func (d *optionsDeleter) Fetch(
	_ context.Context,
	_ scw.Zone,
	_ string,
) ([]fetch.ResourceResult, error) {
	return nil, nil
}

func (d *optionsDeleter) Namespace() string {
	return "options-test"
}

func (d *optionsDeleter) Resource() string {
	return "resource"
}

func (d *optionsDeleter) LocalityType() fetch.LocalityType {
	return fetch.LocalityTypeZone
}

func (d *optionsDeleter) Delete(
	_ context.Context,
	_ scw.Zone,
	_ string,
	_ string,
	opts fetch.DeleteOptions,
) error {
	d.gotOptions = &opts

	return nil
}

func TestGetDeleterPassesOptions(t *testing.T) {
	deleter := &optionsDeleter{}
	fetch.RegisterDeleter(func() fetch.Deleter[scw.Zone] { return deleter })

	deleteFn, ok := fetch.GetDeleter("options-test-resource")
	require.True(t, ok)

	// Recursive deletion must be forwarded as is.
	err := deleteFn(t.Context(), scw.ZoneFrPar1.String(), "project-id", "id-1", fetch.DeleteOptions{
		Recursive: true,
	})
	require.NoError(t, err)
	require.NotNil(t, deleter.gotOptions)
	assert.True(t, deleter.gotOptions.Recursive)

	// So must non-recursive deletion.
	err = deleteFn(
		t.Context(),
		scw.ZoneFrPar1.String(),
		"project-id",
		"id-1",
		fetch.DeleteOptions{},
	)
	require.NoError(t, err)
	require.NotNil(t, deleter.gotOptions)
	assert.False(t, deleter.gotOptions.Recursive)
}
