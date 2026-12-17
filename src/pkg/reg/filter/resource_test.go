package filter

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/goharbor/harbor/src/pkg/reg/model"
)

func TestArtifactTagFilters(t *testing.T) {
	var artifacts = []*model.Artifact{
		{
			Type:   model.ResourceTypeArtifact,
			Digest: "aaaaa",
			Tags: []string{
				"test1",
				"test2",
				"harbor1",
			},
		},
		{
			Type:   model.ResourceTypeArtifact,
			Digest: "bbbbb",
			Tags: []string{
				"test3",
				"harbor2",
			},
		},
		{
			Type:   model.ResourceTypeArtifact,
			Digest: "ccccc",
			Tags: []string{
				"harbor3",
			},
		},
		{
			Type:   model.ResourceTypeArtifact,
			Digest: "ddddd",
		},
	}

	var filters = []*model.Filter{
		{
			Type:  model.FilterTypeTag,
			Value: "test*",
		},
	}

	artFilters, err := BuildArtifactFilters(filters)
	require.Nil(t, err)

	arts, err := artFilters.Filter(artifacts)
	require.Nil(t, err)
	require.Equal(t, 2, len(arts))
	require.EqualValues(t, "aaaaa", arts[0].Digest)
	require.EqualValues(t, []string{"test1", "test2"}, arts[0].Tags)
	require.EqualValues(t, "bbbbb", arts[1].Digest)
	require.EqualValues(t, []string{"test3"}, arts[1].Tags)

	filters = []*model.Filter{
		{
			Type:       model.FilterTypeTag,
			Value:      "test*",
			Decoration: model.Excludes,
		},
	}

	artFilters, err = BuildArtifactFilters(filters)
	require.Nil(t, err)

	arts, err = artFilters.Filter(artifacts)
	require.Nil(t, err)
	require.Equal(t, 4, len(arts))
	require.EqualValues(t, "aaaaa", arts[0].Digest)
	require.EqualValues(t, []string{"harbor1"}, arts[0].Tags)
	require.EqualValues(t, "bbbbb", arts[1].Digest)
	require.EqualValues(t, []string{"harbor2"}, arts[1].Tags)
	require.EqualValues(t, "ccccc", arts[2].Digest)
	require.EqualValues(t, []string{"harbor3"}, arts[2].Tags)
	require.EqualValues(t, "ddddd", arts[3].Digest)
	require.Nil(t, arts[3].Tags)
}

func TestRegexTagFilter(t *testing.T) {
	tagged := &model.Artifact{Digest: "tagged", Tags: []string{"v12", "v12-rc", "latest"}}
	untagged := &model.Artifact{Digest: "untagged"}
	resource := &model.Resource{Metadata: &model.ResourceMetadata{
		Repository: &model.Repository{Name: "library/app"},
		Artifacts:  []*model.Artifact{tagged, untagged},
	}}
	for _, tc := range []struct {
		name, pattern, decoration string
		want                      []*model.Artifact
	}{
		{"matches", `^v\d+$`, model.Matches, []*model.Artifact{{Digest: "tagged", Tags: []string{"v12"}}}},
		{"excludes", `^v\d+$`, model.Excludes, []*model.Artifact{{Digest: "tagged", Tags: []string{"v12-rc", "latest"}}, untagged}},
		{"untagged", "^$", model.Matches, []*model.Artifact{untagged}},
		{"empty pattern", "", model.Excludes, []*model.Artifact{tagged, untagged}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rule := &model.Filter{Type: model.FilterTypeTag, UseRegex: true, Value: tc.pattern, Decoration: tc.decoration}
			selected, err := DoFilterResources([]*model.Resource{resource}, []*model.Filter{rule})
			require.NoError(t, err)
			require.Len(t, selected, 1)
			require.Equal(t, tc.want, selected[0].Metadata.Artifacts)
			require.Equal(t, []string{"v12", "v12-rc", "latest"}, tagged.Tags)
		})
	}
	invalid := &model.Filter{Type: model.FilterTypeTag, UseRegex: true, Value: "["}
	_, err := BuildArtifactFilters([]*model.Filter{invalid})
	require.Error(t, err)
}

func TestArtifactLabelFilters(t *testing.T) {
	var artifacts = []*model.Artifact{
		{
			Type:   model.ResourceTypeArtifact,
			Digest: "aaaaa",
			Tags: []string{
				"test1",
				"test2",
				"harbor1",
			},
			Labels: []string{
				"label1",
			},
		},
		{
			Type:   model.ResourceTypeArtifact,
			Digest: "bbbbb",
			Tags: []string{
				"test3",
				"harbor2",
			},
			Labels: []string{
				"label1",
				"label2",
			},
		},
		{
			Type:   model.ResourceTypeArtifact,
			Digest: "ccccc",
			Tags: []string{
				"harbor3",
			},
			Labels: []string{
				"label3",
			},
		},
		{
			Type:   model.ResourceTypeArtifact,
			Digest: "ddddd",
		},
	}

	var filters = []*model.Filter{
		{
			Type:  model.FilterTypeLabel,
			Value: []string{"label1"},
		},
	}

	artFilters, err := BuildArtifactFilters(filters)
	require.Nil(t, err)

	arts, err := artFilters.Filter(artifacts)
	require.Nil(t, err)
	require.Equal(t, 2, len(arts))
	require.EqualValues(t, "aaaaa", arts[0].Digest)
	require.EqualValues(t, []string{"label1"}, arts[0].Labels)
	require.EqualValues(t, "bbbbb", arts[1].Digest)
	require.EqualValues(t, []string{"label1", "label2"}, arts[1].Labels)

	filters = []*model.Filter{
		{
			Type:       model.FilterTypeLabel,
			Value:      []string{"label1"},
			Decoration: model.Excludes,
		},
	}

	artFilters, err = BuildArtifactFilters(filters)
	require.Nil(t, err)

	arts, err = artFilters.Filter(artifacts)
	require.Nil(t, err)
	require.Equal(t, 2, len(arts))
	require.EqualValues(t, "ccccc", arts[0].Digest)
	require.EqualValues(t, []string{"label3"}, arts[0].Labels)
	require.EqualValues(t, "ddddd", arts[1].Digest)
	require.Nil(t, arts[1].Labels)
}

func TestRegexRepositoryFilter(t *testing.T) {
	repositories := []*model.Repository{{Name: "firstfloor/ldaputils"}, {Name: "firstfloor/hello-world"}, {Name: "firstfloor/other"}, {Name: "other/hello-world"}}
	for _, tc := range []struct {
		pattern string
		regex   bool
		want    int
	}{
		{`^firstfloor/(ldaputils|hello-world)$`, true, 2},
		{`firstfloor/{ldaputils,hello-world}`, false, 2},
		{`ldaputils`, true, 1},
	} {
		f := &model.Filter{Type: model.FilterTypeName, Value: tc.pattern, UseRegex: tc.regex}
		result, err := DoFilterRepositories(repositories, []*model.Filter{f})
		require.NoError(t, err)
		require.Len(t, result, tc.want)
	}
	_, err := BuildRepositoryFilters([]*model.Filter{{Type: model.FilterTypeName, Value: "[", UseRegex: true}})
	require.Error(t, err)
}
