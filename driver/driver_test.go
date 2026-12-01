package driver

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	spotv1 "github.com/rackspace-spot/spot-go-sdk/api/v1"
	"github.com/rancher/kontainer-engine/types"
)

type fakeDriverSpotAPI struct {
	cloudspaces  map[string]*spotv1.CloudSpace
	spotPools    map[string]*spotv1.SpotNodePool
	onDemandPool map[string]*spotv1.OnDemandNodePool
	kubeconfig   string
	deletedCS    []string
	createdCS    []string
	updatedPools []spotv1.SpotNodePool
	getCSErr     error
	deleteCSErr  error
}

func newFakeDriverSpotAPI() *fakeDriverSpotAPI {
	return &fakeDriverSpotAPI{
		cloudspaces:  map[string]*spotv1.CloudSpace{},
		spotPools:    map[string]*spotv1.SpotNodePool{},
		onDemandPool: map[string]*spotv1.OnDemandNodePool{},
	}
}

func (f *fakeDriverSpotAPI) Authenticate(_ context.Context) (string, error) { return "tok", nil }

func (f *fakeDriverSpotAPI) GetCloudspace(_ context.Context, _, name string) (*spotv1.CloudSpace, error) {
	if f.getCSErr != nil {
		return nil, f.getCSErr
	}
	cs, ok := f.cloudspaces[name]
	if !ok {
		return nil, errors.New("cloudspace not found")
	}
	cp := *cs
	return &cp, nil
}

func (f *fakeDriverSpotAPI) CreateCloudspace(_ context.Context, cs spotv1.CloudSpace) error {
	f.createdCS = append(f.createdCS, cs.Name)
	cp := cs
	cp.Status = "Ready"
	f.cloudspaces[cs.Name] = &cp
	return nil
}

func (f *fakeDriverSpotAPI) DeleteCloudspace(_ context.Context, _, name string) error {
	if f.deleteCSErr != nil {
		return f.deleteCSErr
	}
	f.deletedCS = append(f.deletedCS, name)
	delete(f.cloudspaces, name)
	return nil
}

func (f *fakeDriverSpotAPI) GetCloudspaceConfig(_ context.Context, _, _ string) (string, error) {
	return f.kubeconfig, nil
}

func (f *fakeDriverSpotAPI) ListSpotNodePools(_ context.Context, _, _ string) ([]*spotv1.SpotNodePool, error) {
	var out []*spotv1.SpotNodePool
	for _, p := range f.spotPools {
		cp := *p
		out = append(out, &cp)
	}
	return out, nil
}

func (f *fakeDriverSpotAPI) CreateSpotNodePool(_ context.Context, _ string, pool spotv1.SpotNodePool) error {
	cp := pool
	f.spotPools[pool.Name] = &cp
	return nil
}

func (f *fakeDriverSpotAPI) UpdateSpotNodePool(_ context.Context, _ string, pool spotv1.SpotNodePool) error {
	f.updatedPools = append(f.updatedPools, pool)
	cp := pool
	f.spotPools[pool.Name] = &cp
	return nil
}

func (f *fakeDriverSpotAPI) DeleteSpotNodePool(_ context.Context, _, name string) error {
	delete(f.spotPools, name)
	return nil
}

func (f *fakeDriverSpotAPI) GetOnDemandNodePool(_ context.Context, _, name string) (*spotv1.OnDemandNodePool, error) {
	p, ok := f.onDemandPool[name]
	if !ok {
		return nil, errors.New("not found")
	}
	cp := *p
	return &cp, nil
}

func (f *fakeDriverSpotAPI) CreateOnDemandNodePool(_ context.Context, _ string, pool spotv1.OnDemandNodePool) error {
	cp := pool
	f.onDemandPool[pool.Name] = &cp
	return nil
}

func (f *fakeDriverSpotAPI) UpdateOnDemandNodePool(_ context.Context, _ string, pool spotv1.OnDemandNodePool) error {
	cp := pool
	f.onDemandPool[pool.Name] = &cp
	return nil
}

func (f *fakeDriverSpotAPI) ListOnDemandNodePools(_ context.Context, _, _ string) ([]*spotv1.OnDemandNodePool, error) {
	var out []*spotv1.OnDemandNodePool
	for _, p := range f.onDemandPool {
		cp := *p
		out = append(out, &cp)
	}
	return out, nil
}

func (f *fakeDriverSpotAPI) DeleteOnDemandNodePool(_ context.Context, _, name string) error {
	delete(f.onDemandPool, name)
	return nil
}

func newTestDriver(api *fakeDriverSpotAPI) *Driver {
	d := NewDriver().(*Driver)
	d.newClient = func(_ context.Context, _, org string) (*spotClient, error) {
		return &spotClient{api: api, org: org}, nil
	}
	d.ensureSA = func(_ context.Context, _ string, info *types.ClusterInfo) error {
		info.ServiceAccountToken = "sa-token-123"
		return nil
	}
	return d
}

func TestCapabilitiesAndOptions(t *testing.T) {
	ctx := context.Background()
	d := NewDriver()

	caps, err := d.GetCapabilities(ctx)
	if err != nil {
		t.Fatalf("GetCapabilities() error = %v", err)
	}
	if !caps.Capabilities[types.GetVersionCapability] {
		t.Error("expected GetVersionCapability to be true")
	}
	if caps.Capabilities[types.SetVersionCapability] {
		t.Error("expected SetVersionCapability to be false (upgrades unsupported via Spot API)")
	}
	if !caps.Capabilities[types.GetClusterSizeCapability] || !caps.Capabilities[types.SetClusterSizeCapability] {
		t.Error("expected cluster size capabilities to be true")
	}

	k8sCaps, err := d.GetK8SCapabilities(ctx, nil)
	if err != nil {
		t.Fatalf("GetK8SCapabilities() error = %v", err)
	}
	if !k8sCaps.NodePoolScalingSupported || !k8sCaps.L4LoadBalancer.Enabled {
		t.Errorf("unexpected K8S capabilities: %+v", k8sCaps)
	}

	createOpts, err := d.GetDriverCreateOptions(ctx)
	if err != nil {
		t.Fatalf("GetDriverCreateOptions() error = %v", err)
	}
	if _, ok := createOpts.Options[flagK8sVersion]; !ok {
		t.Error("expected kubernetes-version in create options")
	}

	updateOpts, err := d.GetDriverUpdateOptions(ctx)
	if err != nil {
		t.Fatalf("GetDriverUpdateOptions() error = %v", err)
	}
	if _, ok := updateOpts.Options[flagK8sVersion]; ok {
		t.Error("did not expect kubernetes-version in update options")
	}
}

func TestUnsupportedMethods(t *testing.T) {
	ctx := context.Background()
	d := NewDriver()

	if err := d.SetVersion(ctx, &types.ClusterInfo{}, &types.KubernetesVersion{Version: "1.33.0"}); err == nil {
		t.Error("expected SetVersion() to return an unsupported error")
	}
	if err := d.RemoveLegacyServiceAccount(ctx, &types.ClusterInfo{}); err != nil {
		t.Errorf("RemoveLegacyServiceAccount() error = %v", err)
	}
	if err := d.ETCDSave(ctx, nil, nil, "snap"); err == nil {
		t.Error("expected ETCDSave() to return error")
	}
	if _, err := d.ETCDRestore(ctx, nil, nil, "snap"); err == nil {
		t.Error("expected ETCDRestore() to return error")
	}
	if err := d.ETCDRemoveSnapshot(ctx, nil, nil, "snap"); err == nil {
		t.Error("expected ETCDRemoveSnapshot() to return error")
	}
}

func TestSanitizeResourceName(t *testing.T) {
	got, err := sanitizeResourceName("My_Cluster.Name!123")
	if err != nil {
		t.Fatalf("sanitizeResourceName() error = %v", err)
	}
	if got != "my-cluster-name-123" {
		t.Errorf("got %q, want %q", got, "my-cluster-name-123")
	}

	longName := strings.Repeat("a", 80)
	got, err = sanitizeResourceName(longName)
	if err != nil {
		t.Fatalf("sanitizeResourceName(long) error = %v", err)
	}
	if len(got) != 63 {
		t.Errorf("got len %d, want 63", len(got))
	}

	if _, err := sanitizeResourceName("!!!"); err == nil {
		t.Error("expected error for empty sanitized name")
	}
}

func TestDriverCreateUpdatePostCheckRemove(t *testing.T) {
	ctx := context.Background()
	api := newFakeDriverSpotAPI()
	caData := base64.StdEncoding.EncodeToString([]byte("test-ca"))
	api.kubeconfig = `apiVersion: v1
kind: Config
current-context: spot
clusters:
- name: spot-cluster
  cluster:
    server: https://10.0.0.1:6443
    certificate-authority-data: ` + caData + `
contexts:
- name: spot
  context:
    cluster: spot-cluster
    user: admin
users:
- name: admin
  user:
    token: initial-token
`
	d := newTestDriver(api)

	opts := &types.DriverOptions{
		StringOptions: map[string]string{
			"name":           "Prod_Cluster",
			flagRefreshToken: "secret-token",
			flagOrganization: "my-org",
			flagRegion:       "us-east-iad-1",
		},
		IntOptions: map[string]int64{
			flagSpotNodeCount: 2,
		},
		BoolOptions: map[string]bool{},
	}

	info, err := d.Create(ctx, opts, nil)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if len(api.createdCS) != 1 || api.createdCS[0] != "prod-cluster" {
		t.Fatalf("createdCS = %v, want [prod-cluster]", api.createdCS)
	}
	if info.Password != "secret-token" {
		t.Errorf("Password = %q, want secret-token", info.Password)
	}
	if strings.Contains(info.Metadata[metaStateKey], "secret-token") {
		t.Error("refresh token leaked into Metadata")
	}

	// GetVersion & GetClusterSize
	ver, err := d.GetVersion(ctx, info)
	if err != nil || ver.Version == "" {
		t.Fatalf("GetVersion() = (%+v, %v), want non-empty version", ver, err)
	}

	// PostCheck
	api.cloudspaces["prod-cluster"].APIServerEndpoint = "https://10.0.0.1:6443"
	api.cloudspaces["prod-cluster"].SpotNodepools = []*spotv1.SpotNodePool{{Desired: 2}}
	info, err = d.PostCheck(ctx, info)
	if err != nil {
		t.Fatalf("PostCheck() error = %v", err)
	}
	if info.Endpoint != "https://10.0.0.1:6443" {
		t.Errorf("Endpoint = %q, want https://10.0.0.1:6443", info.Endpoint)
	}
	if info.ServiceAccountToken != "sa-token-123" {
		t.Errorf("ServiceAccountToken = %q, want sa-token-123", info.ServiceAccountToken)
	}
	size, err := d.GetClusterSize(ctx, info)
	if err != nil || size.Count != 2 {
		t.Fatalf("GetClusterSize() = (%+v, %v), want 2", size, err)
	}

	// SetClusterSize
	if err := d.SetClusterSize(ctx, info, &types.NodeCount{Count: 4}); err != nil {
		t.Fatalf("SetClusterSize() error = %v", err)
	}
	if info.NodeCount != 4 || len(api.updatedPools) != 1 || api.updatedPools[0].Desired != 4 {
		t.Errorf("SetClusterSize did not scale pool to 4 (NodeCount=%d, updated=%+v)", info.NodeCount, api.updatedPools)
	}

	// Update (enable on-demand pool)
	updateOpts := &types.DriverOptions{
		StringOptions: map[string]string{
			flagOnDemandClass: "gp.vs1.medium-iad",
			flagOnDemandPrice: "0.05",
		},
		IntOptions:  map[string]int64{flagOnDemandCount: 1},
		BoolOptions: map[string]bool{flagOnDemandEnabled: true},
	}
	info, err = d.Update(ctx, info, updateOpts)
	if err != nil {
		t.Fatalf("Update() error = %v", err)
	}
	if len(api.onDemandPool) != 1 {
		t.Errorf("expected 1 on-demand pool after Update, got %d", len(api.onDemandPool))
	}

	// Remove
	if err := d.Remove(ctx, info); err != nil {
		t.Fatalf("Remove() error = %v", err)
	}
	if len(api.deletedCS) != 1 || api.deletedCS[0] != "prod-cluster" {
		t.Errorf("deletedCS = %v, want [prod-cluster]", api.deletedCS)
	}
}

func TestDriverImportAndRemoveSkipsDeletion(t *testing.T) {
	ctx := context.Background()
	api := newFakeDriverSpotAPI()
	api.cloudspaces["existing-cs"] = &spotv1.CloudSpace{
		Name:              "existing-cs",
		Region:            "us-east-iad-1",
		KubernetesVersion: "1.33.0",
		CNI:               "calico",
		Status:            "Ready",
		SpotNodepools: []*spotv1.SpotNodePool{
			{Name: "11111111-1111-4111-8111-111111111111", ServerClass: "gp.vs1.medium-iad", Desired: 3, BidPrice: "$0.02"},
		},
	}
	d := newTestDriver(api)

	opts := &types.DriverOptions{
		StringOptions: map[string]string{
			"name":                   "c-rancher-id",
			flagOrganization:         "my-org",
			flagRefreshToken:         "tok",
			flagImportCloudspaceName: "existing-cs",
		},
		BoolOptions: map[string]bool{
			flagImportExisting: true,
		},
	}

	info, err := d.Create(ctx, opts, nil)
	if err != nil {
		t.Fatalf("Create(import) error = %v", err)
	}
	if len(api.createdCS) != 0 {
		t.Errorf("import should not create cloudspace, created: %v", api.createdCS)
	}

	var state clusterState
	if err := json.Unmarshal([]byte(info.Metadata[metaStateKey]), &state); err != nil {
		t.Fatalf("unmarshal state: %v", err)
	}
	if !state.Imported || state.RancherClusterID != "c-rancher-id" {
		t.Errorf("unexpected imported state: %+v", state)
	}

	if err := d.Remove(ctx, info); err != nil {
		t.Fatalf("Remove(imported) error = %v", err)
	}
	if len(api.deletedCS) != 0 {
		t.Errorf("Remove(imported) must not delete cloudspace, deleted: %v", api.deletedCS)
	}
}

func TestSetClusterSizeRejectsDisabledPrimaryPool(t *testing.T) {
	ctx := context.Background()
	d := newTestDriver(newFakeDriverSpotAPI())
	info := &types.ClusterInfo{}
	s := &clusterState{
		RefreshToken:           "tok",
		Organization:           "org",
		CloudspaceName:         "cs",
		DisablePrimarySpotPool: true,
	}
	if err := s.save(info); err != nil {
		t.Fatalf("save: %v", err)
	}
	if err := d.SetClusterSize(ctx, info, &types.NodeCount{Count: 3}); err == nil {
		t.Error("expected error when scaling cluster with disabled primary spot pool")
	}
}
