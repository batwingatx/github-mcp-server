package github

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"testing"

	"github.com/github/github-mcp-server/pkg/raw"
	"github.com/github/github-mcp-server/pkg/translations"
	"github.com/google/go-github/v89/github"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// With GITHUB_MCP_SINGLE_BODY=true the body is sent once, in the text content.
func Test_GetFileContents_SingleBodyFlag(t *testing.T) {
	t.Setenv("GITHUB_MCP_SINGLE_BODY", "true")

	fileBody := "# Test Repository\n\nThis is a test repository."
	serverTool := GetFileContents(translations.NullTranslationHelper)
	mockedClient := MockHTTPClientWithHandlers(map[string]http.HandlerFunc{
		GetReposGitRefByOwnerByRepoByRef: mockResponse(t, http.StatusOK, "{\"ref\": \"refs/heads/main\", \"object\": {\"sha\": \"\"}}"),
		GetReposByOwnerByRepo:            mockResponse(t, http.StatusOK, "{\"name\": \"repo\", \"default_branch\": \"main\"}"),
		GetReposContentsByOwnerByRepoByPath: func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusOK)
			fc := &github.RepositoryContent{
				Name:    github.Ptr("README.md"),
				Path:    github.Ptr("README.md"),
				SHA:     github.Ptr(gitBlobSHA([]byte(fileBody))),
				Type:    github.Ptr("file"),
				Content: github.Ptr(fileBody),
				Size:    github.Ptr(len(fileBody)),
			}
			b, _ := json.Marshal(fc)
			_, _ = w.Write(b)
		},
	})
	client := mustNewGHClient(t, mockedClient)
	rc, err := raw.NewClient(client, &url.URL{Scheme: "https", Host: "raw.example.com", Path: "/"})
	require.NoError(t, err)
	deps := BaseDeps{Client: client, RawClient: rc}
	request := createMCPRequest(map[string]any{"owner": "owner", "repo": "repo", "path": "README.md", "ref": "refs/heads/main"})
	result, err := serverTool.Handler(deps)(ContextWithDeps(context.Background(), deps), &request)
	require.NoError(t, err)
	require.False(t, result.IsError)
	require.Len(t, result.Content, 2)

	text, ok := result.Content[0].(*mcp.TextContent)
	require.True(t, ok)
	assert.Contains(t, text.Text, fileBody)

	resource, ok := result.Content[1].(*mcp.EmbeddedResource)
	require.True(t, ok)
	require.NotNil(t, resource.Resource)
	assert.NotEmpty(t, resource.Resource.Text)
	assert.NotContains(t, resource.Resource.Text, fileBody)
	assert.NotEmpty(t, resource.Resource.URI)
}
