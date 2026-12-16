// Copyright Project Harbor Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//    http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package filter

import (
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/goharbor/harbor/src/pkg/reg/model"
	"github.com/goharbor/harbor/src/pkg/reg/util"
)

// DoFilterArtifacts filter the artifacts according to the filters
func DoFilterArtifacts(artifacts []*model.Artifact, filters []*model.Filter) ([]*model.Artifact, error) {
	fl, err := BuildArtifactFilters(filters)
	if err != nil {
		return nil, err
	}
	return fl.Filter(artifacts)
}

// BuildArtifactFilters from the defined filters
func BuildArtifactFilters(filters []*model.Filter) (ArtifactFilters, error) {
	var fs ArtifactFilters
	for _, filter := range filters {
		var f ArtifactFilter
		switch filter.Type {
		case model.FilterTypeLabel:
			if labels, ok := filter.Value.([]string); ok {
				f = &artifactLabelFilter{
					labels:     labels,
					decoration: filter.Decoration,
				}
			} else {
				return nil, fmt.Errorf("invalid filter value type for label filter, expecting []string")
			}
		case model.FilterTypeTag:
			tagFilter, err := newTagFilter(filter, false)
			if err != nil {
				return nil, err
			}
			if tagFilter != nil {
				f = TagFilters{tagFilter}
			}
		case model.FilterTypeResource:
			if resourceType, ok := filter.Value.(string); ok {
				// "artifact" covers all kinds of artifacts, only "image" narrows down the result
				if resourceType == model.ResourceTypeImage {
					f = &artifactTypeFilter{
						types: []string{resourceType},
					}
				}
			} else {
				return nil, fmt.Errorf("invalid filter value type for resource filter, expecting string")
			}
		}
		if f != nil {
			fs = append(fs, f)
		}
	}
	return fs, nil
}

// ArtifactFilter filter the artifacts
type ArtifactFilter interface {
	Filter([]*model.Artifact) ([]*model.Artifact, error)
}

// ArtifactFilters is an array of artifact filter
type ArtifactFilters []ArtifactFilter

// Filter artifacts
func (a ArtifactFilters) Filter(artifacts []*model.Artifact) ([]*model.Artifact, error) {
	var err error
	for _, filter := range a {
		artifacts, err = filter.Filter(artifacts)
		if err != nil {
			return nil, err
		}
	}
	return artifacts, nil
}

type artifactTypeFilter struct {
	types []string
}

func (a *artifactTypeFilter) Filter(artifacts []*model.Artifact) ([]*model.Artifact, error) {
	if len(a.types) == 0 {
		return artifacts, nil
	}
	var result []*model.Artifact
	for _, artifact := range artifacts {
		// some adapters (e.g. the native registry adapter) don't know the type of
		// the artifacts, keep them rather than filtering out everything
		if len(artifact.Type) == 0 {
			result = append(result, artifact)
			continue
		}
		for _, t := range a.types {
			if strings.EqualFold(artifact.Type, t) {
				result = append(result, artifact)
				break
			}
		}
	}
	return result, nil
}

// filter the artifacts according to the labels. Only the artifact contains all labels defined
// in the filter is the valid one
type artifactLabelFilter struct {
	labels []string
	// "matches", "excludes"
	decoration string
}

func (a *artifactLabelFilter) Filter(artifacts []*model.Artifact) ([]*model.Artifact, error) {
	if len(a.labels) == 0 {
		return artifacts, nil
	}
	var result []*model.Artifact
	for _, artifact := range artifacts {
		labels := map[string]struct{}{}
		for _, label := range artifact.Labels {
			labels[label] = struct{}{}
		}
		match := true
		for _, label := range a.labels {
			if _, exist := labels[label]; !exist {
				match = false
				break
			}
		}
		// add the artifact to the result list if it contains all labels defined for the filter
		if a.decoration == model.Excludes {
			if !match {
				result = append(result, artifact)
			}
		} else {
			if match {
				result = append(result, artifact)
			}
		}
	}
	return result, nil
}

// filter artifacts according to whether the artifact is tagged or untagged artifact
type artifactTaggedFilter struct {
	tagged bool
}

func (a *artifactTaggedFilter) Filter(artifacts []*model.Artifact) ([]*model.Artifact, error) {
	var result []*model.Artifact
	for _, artifact := range artifacts {
		if a.tagged && len(artifact.Tags) > 0 ||
			!a.tagged && len(artifact.Tags) == 0 {
			result = append(result, artifact)
		}
	}
	return result, nil
}

// TagFilters applies each tag rule to a tag, preserving the original tag spelling.
type TagFilters []tagFilter

type tagFilter func(string) (bool, error)

// BuildTagFilters builds the tag rules for adapters that return a list of tags.
// GitLab historically matches doublestar patterns case-insensitively.
func BuildTagFilters(filters []*model.Filter, ignoreGlobCase bool) (TagFilters, error) {
	var result TagFilters
	for _, f := range filters {
		if f.Type != model.FilterTypeTag {
			continue
		}
		match, err := newTagFilter(f, ignoreGlobCase)
		if err != nil {
			return nil, err
		}
		if match != nil {
			result = append(result, match)
		}
	}
	return result, nil
}

func newTagFilter(f *model.Filter, ignoreGlobCase bool) (tagFilter, error) {
	pattern, ok := f.Value.(string)
	if !ok {
		return nil, errors.New("tag filter value must be a string")
	}
	if pattern == "" {
		return nil, nil
	}
	exclude := f.Decoration == model.Excludes
	if f.UseRegex {
		re, err := regexp.Compile(pattern)
		if err != nil {
			return nil, err
		}
		return func(tag string) (bool, error) {
			return re.MatchString(tag) != exclude, nil
		}, nil
	}
	if ignoreGlobCase {
		pattern = strings.ToLower(pattern)
	}
	return func(tag string) (bool, error) {
		if ignoreGlobCase {
			tag = strings.ToLower(tag)
		}
		matched, err := util.Match(pattern, tag)
		return matched != exclude, err
	}, nil
}

func (fs TagFilters) match(tag string) (bool, error) {
	for _, filter := range fs {
		ok, err := filter(tag)
		if err != nil || !ok {
			return false, err
		}
	}
	return true, nil
}

// FilterTags returns the tags selected by all the filters.
func (fs TagFilters) FilterTags(tags []string) ([]string, error) {
	if len(fs) == 0 {
		return tags, nil
	}
	var result []string
	for _, tag := range tags {
		match, err := fs.match(tag)
		if err != nil {
			return nil, err
		}
		if match {
			result = append(result, tag)
		}
	}
	return result, nil
}

// Filter applies tag rules to each artifact and treats an untagged artifact as an empty tag.
func (fs TagFilters) Filter(artifacts []*model.Artifact) ([]*model.Artifact, error) {
	var result []*model.Artifact
	for _, artifact := range artifacts {
		tagsForMatching := artifact.Tags
		if artifact.IsAcc {
			tagsForMatching = artifact.ParentTags
		}
		if len(tagsForMatching) == 0 {
			match, err := fs.match("")
			if err != nil {
				return nil, err
			}
			if match {
				result = append(result, artifact)
			}
			continue
		}
		tags, err := fs.FilterTags(tagsForMatching)
		if err != nil {
			return nil, err
		}
		if len(tags) > 0 {
			selected := *artifact
			if !artifact.IsAcc {
				selected.Tags = tags
			}
			result = append(result, &selected)
		}
	}
	return result, nil
}
