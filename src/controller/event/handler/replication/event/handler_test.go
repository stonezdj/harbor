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

package event

import (
	"context"
	"testing"

	"github.com/goharbor/harbor/src/controller/replication"
	repctlmodel "github.com/goharbor/harbor/src/controller/replication/model"
	"github.com/goharbor/harbor/src/pkg/reg/model"
	"github.com/goharbor/harbor/src/pkg/task"
	replicationtesting "github.com/goharbor/harbor/src/testing/controller/replication"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestHandleReplicatesSelectedTags(t *testing.T) {
	original := replication.Ctl
	controller := &replicationtesting.Controller{}
	replication.Ctl = controller
	t.Cleanup(func() { replication.Ctl = original })

	policy := &repctlmodel.Policy{
		Enabled: true,
		Trigger: &model.Trigger{Type: model.TriggerTypeEventBased},
		Filters: []*model.Filter{{Type: model.FilterTypeTag, UseRegex: true, Value: `^[0-9]+\.[0-9]+\.[0-9]+$`}},
	}
	ctx := context.Background()
	controller.On("ListPolicies", ctx, mock.Anything).Return([]*repctlmodel.Policy{policy}, nil)
	selected := &model.Resource{Metadata: &model.ResourceMetadata{
		Repository: &model.Repository{Name: "library/app"},
		Artifacts:  []*model.Artifact{{Digest: "digest", Tags: []string{"1.9.0"}}},
	}}
	controller.On("Start", ctx, policy, selected, task.ExecutionTriggerEvent).Return(int64(1), nil).Once()

	event := &Event{Type: EventTypeArtifactPush, Resource: &model.Resource{Metadata: &model.ResourceMetadata{
		Repository: &model.Repository{Name: "library/app"},
		Artifacts:  []*model.Artifact{{Digest: "digest", Tags: []string{"1.9.0", "1.9.0-rc1"}}},
	}}}
	require.NoError(t, Handle(ctx, event))
	controller.AssertExpectations(t)
}
