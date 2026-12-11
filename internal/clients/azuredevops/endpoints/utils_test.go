package endpoints

import (
	"testing"

	"github.com/krateoplatformops/provider-runtime/pkg/helpers"
)

func TestContainsProjectShare_ignoresShareDisplayName(t *testing.T) {
	observed := []ServiceEndpointProjectReference{{
		Name: helpers.StringPtr("deploy-powerbi-sp-gesamp"),
		ProjectReference: &ProjectReference{
			Id:   helpers.StringPtr("fbd0a496-5c7f-432e-adb3-0c1e2442728d"),
			Name: "gesamp",
		},
	}}
	desired := ServiceEndpointProjectReference{
		Name: helpers.StringPtr("deploy-powerbi-sp"),
		ProjectReference: &ProjectReference{
			Id:   helpers.StringPtr("fbd0a496-5c7f-432e-adb3-0c1e2442728d"),
			Name: "gesamp",
		},
	}

	if !ContainsProjectShare(observed, desired) {
		t.Fatal("same project id must count as already shared even if the display name differs")
	}
}

func TestContainsProjectShare_matchesNameWhenIdMissing(t *testing.T) {
	observed := []ServiceEndpointProjectReference{{
		Name: helpers.StringPtr("deploy-powerbi-sp"),
		ProjectReference: &ProjectReference{
			Name: "spc-hr",
		},
	}}
	desired := ServiceEndpointProjectReference{
		Name: helpers.StringPtr("deploy-powerbi-sp-spc-hr"),
		ProjectReference: &ProjectReference{
			Id:   helpers.StringPtr("0379b598-24d1-4be0-9ffb-83e0c21cfabf"),
			Name: "SPC-HR",
		},
	}

	if !ContainsProjectShare(observed, desired) {
		t.Fatal("same project name must count as already shared when one side has no id")
	}
}

func TestContainsProjectShare_differentProject(t *testing.T) {
	observed := []ServiceEndpointProjectReference{{
		Name: helpers.StringPtr("deploy-powerbi-sp"),
		ProjectReference: &ProjectReference{
			Id:   helpers.StringPtr("aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa"),
			Name: "gesamp",
		},
	}}
	desired := ServiceEndpointProjectReference{
		Name: helpers.StringPtr("deploy-powerbi-sp"),
		ProjectReference: &ProjectReference{
			Id:   helpers.StringPtr("bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb"),
			Name: "mobile",
		},
	}

	if ContainsProjectShare(observed, desired) {
		t.Fatal("a different project must still look like a missing share")
	}
}

func TestEqual_shareAliasDriftNeedsUpdate(t *testing.T) {
	id := helpers.StringPtr("909812b6-7763-444a-b7b7-fec9ec2ef9b7")
	url := helpers.StringPtr("https://api.powerbi.com")
	typ := helpers.StringPtr("PowerBIService")
	project := &ProjectReference{
		Id:   helpers.StringPtr("fbd0a496-5c7f-432e-adb3-0c1e2442728d"),
		Name: "gesamp",
	}

	desired := &ServiceEndpoint{
		Id:   id,
		Url:  url,
		Type: typ,
		ServiceEndpointProjectReferences: []ServiceEndpointProjectReference{{
			Name:             helpers.StringPtr("deploy-powerbi-sp"),
			ProjectReference: project,
		}},
	}
	observed := &ServiceEndpoint{
		Id:   id,
		Url:  url,
		Type: typ,
		ServiceEndpointProjectReferences: []ServiceEndpointProjectReference{{
			Name:             helpers.StringPtr("deploy-powerbi-sp-gesamp"),
			ProjectReference: project,
		}},
	}

	if Equal(desired, observed) {
		t.Fatal("alias drift on an existing project share must trigger Update")
	}
	if !ContainsProjectShare(observed.ServiceEndpointProjectReferences, desired.ServiceEndpointProjectReferences[0]) {
		t.Fatal("alias drift must not look like a missing share")
	}
}

func TestMergeShareAliases_updatesOneProjectKeepsOthers(t *testing.T) {
	gesampID := helpers.StringPtr("fbd0a496-5c7f-432e-adb3-0c1e2442728d")
	mobileID := helpers.StringPtr("8fbd854b-0cf4-4ece-a3ba-fade535dc756")
	observed := []ServiceEndpointProjectReference{
		{
			Name: helpers.StringPtr("deploy-powerbi-sp-gesamp"),
			ProjectReference: &ProjectReference{
				Id:   gesampID,
				Name: "gesamp",
			},
		},
		{
			Name: helpers.StringPtr("deploy-powerbi-sp-mobile"),
			ProjectReference: &ProjectReference{
				Id:   mobileID,
				Name: "mobile",
			},
		},
	}
	desired := []ServiceEndpointProjectReference{{
		Name: helpers.StringPtr("deploy-powerbi-sp"),
		ProjectReference: &ProjectReference{
			Id:   gesampID,
			Name: "gesamp",
		},
	}}

	merged, changed := MergeShareAliases(observed, desired)
	if !changed {
		t.Fatal("expected alias change on gesamp")
	}
	if helpers.String(merged[0].Name) != "deploy-powerbi-sp" {
		t.Fatalf("gesamp alias: got %q", helpers.String(merged[0].Name))
	}
	if helpers.String(merged[1].Name) != "deploy-powerbi-sp-mobile" {
		t.Fatalf("mobile alias must be unchanged, got %q", helpers.String(merged[1].Name))
	}
}
