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

package doublestar

import (
	"github.com/bmatcuk/doublestar"
	"github.com/goharbor/harbor/src/lib/selector"
	"github.com/goharbor/harbor/src/lib/selector/selectors/pattern"
)

const (
	Kind         = "doublestar"
	Matches      = pattern.Matches
	Excludes     = pattern.Excludes
	RepoMatches  = pattern.RepoMatches
	RepoExcludes = pattern.RepoExcludes
	NSMatches    = pattern.NSMatches
	NSExcludes   = pattern.NSExcludes
)

// New builds a doublestar selector. An empty glob matches every value.
func New(decoration string, value interface{}, extras string) selector.Selector {
	glob, _ := value.(string)
	return pattern.New(decoration, extras, func(candidate string) (bool, error) {
		if glob == "" {
			return true, nil
		}
		return doublestar.Match(glob, candidate)
	})
}
