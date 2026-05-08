package update

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCheckForUpdate_Old(t *testing.T) {
	info, err := Check(t.Context(), "v0.10.0", testClient{"v0.11.0"})
	require.NoError(t, err)
	require.NotNil(t, info)
	require.True(t, info.Available())
}

func TestCheckForUpdate_Beta(t *testing.T) {
	t.Run("current is stable", func(t *testing.T) {
		info, err := Check(t.Context(), "v0.10.0", testClient{"v0.11.0-beta.1"})
		require.NoError(t, err)
		require.NotNil(t, info)
		require.False(t, info.Available())
	})

	t.Run("current is also beta", func(t *testing.T) {
		info, err := Check(t.Context(), "v0.11.0-beta.1", testClient{"v0.11.0-beta.2"})
		require.NoError(t, err)
		require.NotNil(t, info)
		require.True(t, info.Available())
	})

	t.Run("current is beta, latest isn't", func(t *testing.T) {
		info, err := Check(t.Context(), "v0.11.0-beta.1", testClient{"v0.11.0"})
		require.NoError(t, err)
		require.NotNil(t, info)
		require.True(t, info.Available())
	})
}

type testClient struct{ tag string }

// Latest implements Client.
func (t testClient) Latest(ctx context.Context) (*Release, error) {
	return &Release{
		TagName: t.tag,
		HTMLURL: "https://example.org",
	}, nil
}


func TestInfo_IsDevelopment(t *testing.T) {
	t.Parallel()

	tests := []struct {
		current string
		want    bool
	}{
		{"devel", true},
		{"unknown", true},
		{"v0.1.0-dirty", true},
		{"v0.0.0-0.20251231235959-06c807842604", true},
		{"v0.10.0", false},
		{"v1.0.0", false},
		{"v0.5.0-beta.1", false},
	}

	for _, tt := range tests {
		t.Run(tt.current, func(t *testing.T) {
			t.Parallel()
			info := Info{Current: tt.current}
			require.Equal(t, tt.want, info.IsDevelopment())
		})
	}
}

func TestInfo_Available(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		current string
		latest  string
		want    bool
	}{
		{"same version", "v1.0.0", "v1.0.0", false},
		{"newer available", "v1.0.0", "v1.1.0", true},
		{"current pre-release, latest stable", "v1.0.0-beta", "v1.0.0", true},
		{"latest pre-release, current stable", "v1.0.0", "v1.1.0-beta", false},
		{"both pre-release, different", "v1.0.0-beta.1", "v1.0.0-beta.2", true},
		{"both pre-release, same", "v1.0.0-beta", "v1.0.0-beta", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			info := Info{Current: tt.current, Latest: tt.latest}
			require.Equal(t, tt.want, info.Available())
		})
	}
}

type failingClient struct{}

func (f failingClient) Latest(ctx context.Context) (*Release, error) {
	return nil, errors.New("connection refused")
}

func TestCheck_Error(t *testing.T) {
	info, err := Check(t.Context(), "v1.0.0", failingClient{})
	require.Error(t, err)
	require.Contains(t, err.Error(), "failed to fetch latest release")
	require.Equal(t, "v1.0.0", info.Current)
	require.Equal(t, "v1.0.0", info.Latest)
}