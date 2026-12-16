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

package pattern_test

import (
	"testing"

	"github.com/goharbor/harbor/src/lib/selector"
	"github.com/goharbor/harbor/src/lib/selector/selectors/index"
	"github.com/goharbor/harbor/src/lib/selector/selectors/pattern"
	"github.com/stretchr/testify/require"
)

func TestRegexExcludes(t *testing.T) {
	mixed := &selector.Candidate{Repository: "app", Tags: []string{"v1", "latest"}}
	release := &selector.Candidate{Repository: "tool", Tags: []string{"v2"}}
	untagged := &selector.Candidate{Repository: "app"}
	candidates := []*selector.Candidate{mixed, release, untagged}
	for _, tc := range []struct {
		decoration, expression, extras string
		want                           []*selector.Candidate
	}{
		{pattern.Excludes, "^v[0-9]+$", `{"untagged":true}`, []*selector.Candidate{mixed}},
		{pattern.Excludes, "^v[0-9]+$", "", []*selector.Candidate{mixed, untagged}},
		{pattern.RepoExcludes, "^app$", "", []*selector.Candidate{release}},
	} {
		matcher, err := index.Get(pattern.Regex, tc.decoration, tc.expression, tc.extras)
		require.NoError(t, err)
		selected, err := matcher.Select(candidates)
		require.NoError(t, err)
		require.Equal(t, tc.want, selected)
	}
}
