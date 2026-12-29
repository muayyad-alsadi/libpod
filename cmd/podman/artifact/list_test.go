package artifact

import (
	"testing"

	"go.podman.io/common/pkg/libartifact"
)

func TestArtifactRepositoryAndTag(t *testing.T) {
	tests := []struct {
		name     string
		artifact string
		repo     string
		tag      string
		wantErr  bool
	}{
		{
			name:     "named and tagged",
			artifact: "quay.io/foo/bar:latest",
			repo:     "quay.io/foo/bar",
			tag:      "latest",
		},
		{
			name:     "named without tag",
			artifact: "localhost/test/artifact1",
			repo:     "localhost/test/artifact1",
		},
		{
			name:     "unnamed artifact",
			artifact: "",
			repo:     "<none>",
			tag:      "<none>",
		},
		{
			name:     "invalid name",
			artifact: "INVALID",
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo, tag, err := artifactRepositoryAndTag(&libartifact.Artifact{Name: tt.artifact})
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if repo != tt.repo {
				t.Errorf("repo = %q, want %q", repo, tt.repo)
			}
			if tag != tt.tag {
				t.Errorf("tag = %q, want %q", tag, tt.tag)
			}
		})
	}
}
