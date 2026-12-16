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

package pattern

import "fmt"

// Metadata describes a persisted retention or immutability selector.
type Metadata struct {
	Kind       string `json:"kind" valid:"Required;Match(^doublestar$|^regex$)"`
	Decoration string `json:"decoration" valid:"Required"`
	Pattern    string `json:"pattern" valid:"Required"`
	Extras     string `json:"extras,omitempty"`
}

// ValidateRegexSelectors checks regex syntax and the decorations supported at each rule position.
func ValidateRegexSelectors(tags []*Metadata, scopes map[string][]*Metadata) error {
	for _, s := range tags {
		if err := s.validateRegex(Matches, Excludes); err != nil {
			return err
		}
	}
	for scope, selectors := range scopes {
		for _, s := range selectors {
			var err error
			switch scope {
			case "repository":
				err = s.validateRegex(RepoMatches, RepoExcludes)
			case "project":
				err = s.validateRegex(NSMatches, NSExcludes)
			default:
				if s != nil && s.Kind == Regex {
					return fmt.Errorf("unsupported regex selector scope %q", scope)
				}
			}
			if err != nil {
				return err
			}
		}
	}
	return nil
}

func (s *Metadata) validateRegex(include, exclude string) error {
	if s == nil {
		return fmt.Errorf("missing selector")
	}
	if s.Kind != Regex {
		return nil
	}
	if s.Decoration != include && s.Decoration != exclude {
		return fmt.Errorf("regex selector decoration must be %q or %q", include, exclude)
	}
	_, err := compileRegex(s.Pattern)
	return err
}
