package driver

import (
	"encoding/json"
	"testing"
)

func TestBuildGenericEngineConfigPatch(t *testing.T) {
	s := &clusterState{
		Region:            "us-east-iad-1",
		KubernetesVersion: "1.33.0",
		CNI:               "calico",
		GPUEnabled:        true,
		SpotPoolName:      "11111111-1111-4111-8111-111111111111",
		SpotServerClass:   "gp.vs1.medium-iad",
		SpotNodeCount:     3,
		SpotBidPrice:      "$0.02",
		SpotAutoscaling:   true,
		SpotMinNodes:      1,
		SpotMaxNodes:      5,
		OnDemandEnabled:   true,
		OnDemandPoolName:  "22222222-2222-4222-8222-222222222222",
		OnDemandClass:     "gp.vs1.large-iad",
		OnDemandCount:     1,
		OnDemandPrice:     "0.10",
		AdditionalSpotPools: []SpotPoolConfig{
			{Name: "33333333-3333-4333-8333-333333333333", ServerClass: "gp.vs1.small-iad", NodeCount: 2, BidPrice: "0.01"},
		},
		AutopilotPools: []AutopilotPoolConfig{
			{Name: "44444444-4444-4444-8444-444444444444", VCPUs: 8, MemoryPerVCPU: "4", BudgetPerHour: "0.25"},
		},
	}

	raw, err := buildGenericEngineConfigPatch(s)
	if err != nil {
		t.Fatalf("buildGenericEngineConfigPatch() error = %v", err)
	}

	var doc struct {
		Spec struct {
			GenericEngineConfig map[string]any `json:"genericEngineConfig"`
		} `json:"spec"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("unmarshal patch: %v", err)
	}
	cfg := doc.Spec.GenericEngineConfig
	if cfg["spotBidPrice"] != "0.02" {
		t.Errorf("spotBidPrice = %v, want 0.02 (normalized)", cfg["spotBidPrice"])
	}
	if cfg["rackspaceSpotRegion"] != "us-east-iad-1" {
		t.Errorf("rackspaceSpotRegion = %v", cfg["rackspaceSpotRegion"])
	}
	if cfg["additionalSpotPools"] == "[]" {
		t.Error("expected non-empty additionalSpotPools JSON")
	}
	if cfg["autopilotPools"] == "[]" {
		t.Error("expected non-empty autopilotPools JSON")
	}
}

func TestBuildGenericEngineConfigPatchEmptyPools(t *testing.T) {
	raw, err := buildGenericEngineConfigPatch(&clusterState{})
	if err != nil {
		t.Fatalf("buildGenericEngineConfigPatch() error = %v", err)
	}
	var doc struct {
		Spec struct {
			GenericEngineConfig map[string]any `json:"genericEngineConfig"`
		} `json:"spec"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("unmarshal patch: %v", err)
	}
	if doc.Spec.GenericEngineConfig["additionalSpotPools"] != "[]" {
		t.Errorf("additionalSpotPools = %v, want []", doc.Spec.GenericEngineConfig["additionalSpotPools"])
	}
	if doc.Spec.GenericEngineConfig["autopilotPools"] != "[]" {
		t.Errorf("autopilotPools = %v, want []", doc.Spec.GenericEngineConfig["autopilotPools"])
	}
}
