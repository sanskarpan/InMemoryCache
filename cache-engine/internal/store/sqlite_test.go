package store

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSQLiteStoreRoundTrip(t *testing.T) {
	store, err := NewSQLiteStore(t.TempDir()+"/cache.db", 0)
	require.NoError(t, err)
	t.Cleanup(func() {
		require.NoError(t, store.Close())
	})

	require.NoError(t, store.Set(context.Background(), "k", []byte("value")))
	got, err := store.Get(context.Background(), "k")
	require.NoError(t, err)
	assert.Equal(t, []byte("value"), got)

	store.SetLatency(5 * time.Millisecond)
	assert.Equal(t, 5*time.Millisecond, store.GetLatency())
}

func TestSQLiteStoreEmptyValueRoundTrip(t *testing.T) {
	store, err := NewSQLiteStore(t.TempDir()+"/cache.db", 0)
	require.NoError(t, err)
	t.Cleanup(func() {
		require.NoError(t, store.Close())
	})

	require.NoError(t, store.Set(context.Background(), "empty", []byte{}))
	got, err := store.Get(context.Background(), "empty")
	require.NoError(t, err)
	assert.Empty(t, got)

	// Mixed sequence: empty, non-empty, empty again — to confirm
	// the substitution doesn't leak across writes.
	require.NoError(t, store.Set(context.Background(), "v1", []byte("hello")))
	got, _ = store.Get(context.Background(), "v1")
	assert.Equal(t, []byte("hello"), got)
	require.NoError(t, store.Set(context.Background(), "v1", []byte{}))
	got, _ = store.Get(context.Background(), "v1")
	assert.Empty(t, got)
}
