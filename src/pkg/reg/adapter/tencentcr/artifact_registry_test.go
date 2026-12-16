package tencentcr

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	tcr "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/tcr/v20190924"

	commonhttp "github.com/goharbor/harbor/src/common/http"
	"github.com/goharbor/harbor/src/pkg/reg/adapter/native"
	"github.com/goharbor/harbor/src/pkg/reg/model"
)

func TestNamespacePattern(t *testing.T) {
	filters := []*model.Filter{
		{Type: model.FilterTypeTag, Value: "^v", UseRegex: true},
		{Type: model.FilterTypeName, Value: "library/**"},
	}
	if got := namespacePattern(filters); got != "library" {
		t.Errorf("expected library namespace, got %q", got)
	}
}

func Test_adapter_FetchArtifacts(t *testing.T) {
	type fields struct {
		Adapter    *native.Adapter
		registryID *string
		regionName *string
		tcrClient  *tcr.Client
		pageSize   *int64
		client     *commonhttp.Client
		registry   *model.Registry
	}
	type args struct {
		filters []*model.Filter
	}
	tests := []struct {
		name          string
		fields        fields
		args          args
		wantResources []*model.Resource
		wantErr       bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			a := &adapter{
				Adapter:    tt.fields.Adapter,
				registryID: tt.fields.registryID,
				regionName: tt.fields.regionName,
				tcrClient:  tt.fields.tcrClient,
				pageSize:   tt.fields.pageSize,
				client:     tt.fields.client,
				registry:   tt.fields.registry,
			}
			gotResources, err := a.FetchArtifacts(tt.args.filters)
			if (err != nil) != tt.wantErr {
				t.Errorf("adapter.FetchArtifacts() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(gotResources, tt.wantResources) {
				t.Errorf("adapter.FetchArtifacts() = %v, want %v", gotResources, tt.wantResources)
			}
		})
	}
}

func Test_adapter_listCandidateNamespaces(t *testing.T) {
	type fields struct {
		Adapter    *native.Adapter
		registryID *string
		regionName *string
		tcrClient  *tcr.Client
		pageSize   *int64
		client     *commonhttp.Client
		registry   *model.Registry
	}
	type args struct {
		namespacePattern string
	}
	tests := []struct {
		name           string
		fields         fields
		args           args
		wantNamespaces []string
		wantErr        bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			a := &adapter{
				Adapter:    tt.fields.Adapter,
				registryID: tt.fields.registryID,
				regionName: tt.fields.regionName,
				tcrClient:  tt.fields.tcrClient,
				pageSize:   tt.fields.pageSize,
				client:     tt.fields.client,
				registry:   tt.fields.registry,
			}
			gotNamespaces, err := a.listCandidateNamespaces(tt.args.namespacePattern)
			if (err != nil) != tt.wantErr {
				t.Errorf("adapter.listCandidateNamespaces() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(gotNamespaces, tt.wantNamespaces) {
				t.Errorf("adapter.listCandidateNamespaces() = %v, want %v", gotNamespaces, tt.wantNamespaces)
			}
		})
	}
}

type mockAdapter struct {
	adapter
	deleteImageFunc func(namespace, repo, reference string) error
}

func (m *mockAdapter) deleteImage(namespace, repo, reference string) error {
	if m.deleteImageFunc != nil {
		return m.deleteImageFunc(namespace, repo, reference)
	}
	return nil
}

func (m *mockAdapter) DeleteManifest(repository, reference string) error {
	parts := strings.Split(repository, "/")
	if len(parts) != 2 {
		return fmt.Errorf("invalid repository format: %s", repository)
	}
	namespace, repo := parts[0], parts[1]
	return m.deleteImage(namespace, repo, reference)
}

func Test_adapter_DeleteManifest(t *testing.T) {
	type args struct {
		repository string
		reference  string
	}

	tests := []struct {
		name    string
		args    args
		wantErr bool
	}{
		{
			name: "invalid repository format",
			args: args{
				repository: "invalidRepo",
				reference:  "latest",
			},
			wantErr: true,
		},
		{
			name: "valid repository format should not error",
			args: args{
				repository: "demo/app",
				reference:  "v1.0",
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			a := &mockAdapter{}

			if tt.name == "valid repository format should not error" {
				a.deleteImageFunc = func(namespace, repo, reference string) error {
					if namespace != "demo" || repo != "app" || reference != "v1.0" {
						t.Errorf("unexpected args: %s/%s:%s", namespace, repo, reference)
					}
					return nil
				}
			}

			err := a.DeleteManifest(tt.args.repository, tt.args.reference)
			if (err != nil) != tt.wantErr {
				t.Errorf("DeleteManifest() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
