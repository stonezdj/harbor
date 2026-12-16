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

// Package pattern selects candidates by tag, repository or namespace.
package pattern

import (
	"encoding/json"
	"fmt"
	"regexp"

	"github.com/goharbor/harbor/src/lib/selector"
)

const (
	Regex        = "regex"
	Matches      = "matches"
	Excludes     = "excludes"
	RepoMatches  = "repoMatches"
	RepoExcludes = "repoExcludes"
	NSMatches    = "nsMatches"
	NSExcludes   = "nsExcludes"
)

type candidateSelector struct {
	decoration string
	untagged   bool
	match      func(string) (bool, error)
}

// New applies the supplied matcher using the selector's include/exclude and untagged settings.
func New(decoration, extras string, match func(string) (bool, error)) selector.Selector {
	untagged := decoration != Excludes
	if extras != "" {
		var settings struct {
			Untagged bool `json:"untagged"`
		}
		if err := json.Unmarshal([]byte(extras), &settings); err == nil {
			untagged = settings.Untagged
		}
	}
	return &candidateSelector{decoration: decoration, untagged: untagged, match: match}
}

// NewRegex compiles the expression once for the candidates in this selector.
func NewRegex(decoration, expression, extras string) (selector.Selector, error) {
	re, err := compileRegex(expression)
	if err != nil {
		return nil, err
	}
	return New(decoration, extras, func(value string) (bool, error) {
		return re.MatchString(value), nil
	}), nil
}

func compileRegex(expression string) (*regexp.Regexp, error) {
	if expression == "" {
		return nil, fmt.Errorf("regular expression is required")
	}
	re, err := regexp.Compile(expression)
	if err != nil {
		return nil, fmt.Errorf("invalid regular expression %q: %w", expression, err)
	}
	return re, nil
}

func (s *candidateSelector) Select(candidates []*selector.Candidate) ([]*selector.Candidate, error) {
	var selected []*selector.Candidate
	for _, c := range candidates {
		ok, err := s.selectCandidate(c)
		if err != nil {
			return nil, err
		}
		if ok {
			selected = append(selected, c)
		}
	}
	return selected, nil
}

func (s *candidateSelector) selectCandidate(c *selector.Candidate) (bool, error) {
	var value string
	switch s.decoration {
	case Matches, Excludes:
		exclude := s.decoration == Excludes
		if len(c.Tags) == 0 {
			return s.untagged != exclude, nil
		}
		// Retention selects the whole artifact if any of its tags satisfies the rule.
		for _, tag := range c.Tags {
			matched, err := s.match(tag)
			if err != nil {
				return false, err
			}
			if matched != exclude {
				return true, nil
			}
		}
		return false, nil
	case RepoMatches, RepoExcludes:
		value = c.Repository
	case NSMatches, NSExcludes:
		value = c.Namespace
	}
	if value == "" {
		return false, nil
	}
	matched, err := s.match(value)
	return matched != (s.decoration == RepoExcludes || s.decoration == NSExcludes), err
}
