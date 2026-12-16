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

package index

import (
	"slices"
	"sync"

	"github.com/goharbor/harbor/src/lib/errors"
	"github.com/goharbor/harbor/src/lib/selector"
	"github.com/goharbor/harbor/src/lib/selector/selectors/doublestar"
	"github.com/goharbor/harbor/src/lib/selector/selectors/pattern"
)

func init() {
	decorations := []string{
		pattern.Matches,
		pattern.Excludes,
		pattern.RepoMatches,
		pattern.RepoExcludes,
		pattern.NSMatches,
		pattern.NSExcludes,
	}
	Register(doublestar.Kind, decorations, doublestar.New)
	register(pattern.Regex, decorations, pattern.NewRegex)

	// Register label selector
	// Register(label.Kind, []string{label.With, label.Without}, label.New)
}

// index for keeping the mapping between selector meta and its implementation
var index sync.Map

// IndexedMeta describes the indexed selector
type IndexedMeta struct {
	Kind        string   `json:"kind"`
	Decorations []string `json:"decorations"`
}

// indexedItem defined item kept in the index
type indexedItem struct {
	Meta    *IndexedMeta
	Factory func(decoration, pattern, extras string) (selector.Selector, error)
}

// Register the selector with the corresponding selector kind and decoration
func Register(kind string, decorations []string, factory selector.Factory) {
	if len(kind) == 0 || factory == nil {
		// do nothing
		return
	}

	register(kind, decorations, func(decoration, pattern, extras string) (selector.Selector, error) {
		return factory(decoration, pattern, extras), nil
	})
}

func register(kind string, decorations []string, factory func(string, string, string) (selector.Selector, error)) {
	index.Store(kind, &indexedItem{
		Meta: &IndexedMeta{
			Kind:        kind,
			Decorations: decorations,
		},
		Factory: factory,
	})
}

// Get selector with the provided kind and decoration
func Get(kind, decoration, pattern, extras string) (selector.Selector, error) {
	if len(kind) == 0 || len(decoration) == 0 {
		return nil, errors.New("empty selector kind or decoration")
	}

	v, ok := index.Load(kind)
	if !ok {
		return nil, errors.Errorf("selector %s is not registered", kind)
	}

	item := v.(*indexedItem)
	if slices.Contains(item.Meta.Decorations, decoration) {
		return item.Factory(decoration, pattern, extras)
	}

	return nil, errors.Errorf("decoration %s of selector %s is not supported", decoration, kind)
}

// Index returns all the declarative selectors
func Index() []*IndexedMeta {
	all := make([]*IndexedMeta, 0)

	index.Range(func(_, v any) bool {
		if item, ok := v.(*indexedItem); ok {
			all = append(all, item.Meta)
			return true
		}

		return false
	})

	return all
}
