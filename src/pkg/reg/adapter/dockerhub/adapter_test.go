package dockerhub

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/h2non/gock.v1"

	"github.com/goharbor/harbor/src/pkg/reg/model"
)

const (
	testUser     = ""
	testPassword = ""
)

func mockRequest() *gock.Request {
	return gock.New("https://hub.docker.com")
}

func getMockAdapter(t *testing.T) *adapter {
	r := &model.Registry{
		Type: model.RegistryTypeDockerHub,
		URL:  baseURL,
		Credential: &model.Credential{
			AccessKey:    testUser,
			AccessSecret: testPassword,
		},
	}
	ad, err := newAdapter(r)
	if err != nil {
		t.Fatalf("Failed to call newAdapter(), reason=[%v]", err)
	}
	a := ad.(*adapter)
	gock.InterceptClient(a.client.client)
	return a
}

func TestInfo(t *testing.T) {
	adapter := &adapter{}
	info, err := adapter.Info()
	require.Nil(t, err)
	require.Equal(t, 1, len(info.SupportedResourceTypes))
	assert.Equal(t, model.ResourceTypeImage, info.SupportedResourceTypes[0])
	assert.Equal(t, model.RepositoryPathComponentTypeOnlyTwo, info.SupportedRepositoryPathComponentType)
}

func TestListCandidateNamespaces(t *testing.T) {
	adapter := &adapter{}
	namespaces, err := adapter.listCandidateNamespaces("library/*")
	require.Nil(t, err)
	require.Equal(t, 1, len(namespaces))
	assert.Equal(t, "library", namespaces[0])
}

func TestListNamespaces(t *testing.T) {
	defer gock.Off()
	gock.Observe(gock.DumpRequest)

	mockRequest().Get("/v2/repositories/namespaces").
		Reply(http.StatusOK).BodyString("{}")

	a := getMockAdapter(t)

	namespaces, err := a.listNamespaces()
	assert.Nil(t, err)
	for _, ns := range namespaces {
		fmt.Println(ns)
	}
}

func TestFetchArtifacts(t *testing.T) {
	defer gock.Off()
	gock.Observe(gock.DumpRequest)

	mockRequest().Get("/v2/repositories/goharbor/").
		Reply(http.StatusOK).BodyString("{}")

	a := getMockAdapter(t)
	_, err := a.FetchArtifacts([]*model.Filter{
		{
			Type:  model.FilterTypeName,
			Value: "goharbor/harbor-core",
		},
	})
	require.Nil(t, err)
}

func TestFetchArtifactsStableTags(t *testing.T) {
	defer gock.Off()
	mockRequest().Get("/v2/repositories/example/$").Reply(http.StatusOK).JSON(ReposResp{
		Repos: []Repo{{Namespace: "example", Name: "app"}, {Namespace: "example", Name: "preview"}},
	})
	mockRequest().Get("/v2/repositories/example/app/tags/").Reply(http.StatusOK).JSON(TagsResp{
		Tags: []Tag{{Name: "1.10.0-alpha"}, {Name: "1.9.01"}, {Name: "1.9.0"}, {Name: "1.9.0-rc2"}, {Name: "1.9.0-rc1"}, {Name: "1.8.0"}},
	})
	mockRequest().Get("/v2/repositories/example/preview/tags/").Reply(http.StatusOK).JSON(TagsResp{
		Tags: []Tag{{Name: "2.0.0-beta"}},
	})
	resources, err := getMockAdapter(t).FetchArtifacts([]*model.Filter{
		{Type: model.FilterTypeName, Value: "example/**"},
		{Type: model.FilterTypeTag, UseRegex: true, Value: `^[0-9]+\.[0-9]+\.[0-9]+$`},
	})
	require.NoError(t, err)
	require.Len(t, resources, 1)
	require.Equal(t, "example/app", resources[0].Metadata.Repository.Name)
	require.Equal(t, []*model.Artifact{{Tags: []string{"1.9.01"}}, {Tags: []string{"1.9.0"}}, {Tags: []string{"1.8.0"}}}, resources[0].Metadata.Artifacts)
}
