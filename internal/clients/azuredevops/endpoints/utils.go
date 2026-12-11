package endpoints

import (
	"reflect"
	"strings"

	"github.com/krateoplatformops/provider-runtime/pkg/helpers"
)

func EqualResourceData(a *ServiceEndpoint, b *ServiceEndpoint) bool {
	if helpers.String(a.Id) != helpers.String(b.Id) {
		return false
	}

	if helpers.String(a.Url) != helpers.String(b.Url) {
		return false
	}
	if helpers.String(a.Description) != helpers.String(b.Description) {
		return false
	}

	if helpers.String(a.Type) != helpers.String(b.Type) {
		return false
	}

	if !strings.EqualFold(helpers.String(a.Owner), helpers.String(b.Owner)) {
		return false
	}

	if !reflect.DeepEqual(a.Data, b.Data) {
		return false
	}

	return true
}

func EqualServiceEndpointProjectReferences(a *ServiceEndpoint, b *ServiceEndpoint) bool {
	if a == nil || b == nil {
		return a == b
	}

	for _, ref := range a.ServiceEndpointProjectReferences {
		match, ok := findProjectShare(b.ServiceEndpointProjectReferences, ref)
		if !ok {
			return false
		}
		if helpers.String(ref.Name) != helpers.String(match.Name) {
			return false
		}
		if helpers.String(ref.Description) != helpers.String(match.Description) {
			return false
		}
	}

	return true
}

func Equal(a *ServiceEndpoint, b *ServiceEndpoint) bool {
	if !EqualResourceData(a, b) {
		return false
	}

	if !EqualServiceEndpointProjectReferences(a, b) {
		return false
	}

	return true
}

// ContainsProjectShare reports whether the service connection is already
// linked to the same Azure DevOps project. The per-project display name is
// ignored: Azure rejects a second share of the same project with TF400898.
func ContainsProjectShare(refs []ServiceEndpointProjectReference, want ServiceEndpointProjectReference) bool {
	_, ok := findProjectShare(refs, want)
	return ok
}

func findProjectShare(refs []ServiceEndpointProjectReference, want ServiceEndpointProjectReference) (ServiceEndpointProjectReference, bool) {
	for _, el := range refs {
		if sameProjectShare(el, want) {
			return el, true
		}
	}
	return ServiceEndpointProjectReference{}, false
}

// MergeShareAliases copies observed shares and applies desired name/description
// on projects that are already linked. Other projects on the connection are
// left untouched so a PUT cannot drop existing shares.
func MergeShareAliases(observed, desired []ServiceEndpointProjectReference) (merged []ServiceEndpointProjectReference, changed bool) {
	merged = append([]ServiceEndpointProjectReference{}, observed...)
	for _, want := range desired {
		for i := range merged {
			if !sameProjectShare(merged[i], want) {
				continue
			}
			if helpers.String(merged[i].Name) != helpers.String(want.Name) {
				merged[i].Name = want.Name
				changed = true
			}
			if helpers.String(merged[i].Description) != helpers.String(want.Description) {
				merged[i].Description = want.Description
				changed = true
			}
			break
		}
	}
	return merged, changed
}

func sameProjectShare(a, b ServiceEndpointProjectReference) bool {
	if a.ProjectReference == nil || b.ProjectReference == nil {
		return false
	}
	idA := helpers.String(a.ProjectReference.Id)
	idB := helpers.String(b.ProjectReference.Id)
	if idA != "" && idB != "" {
		return strings.EqualFold(idA, idB)
	}
	return strings.EqualFold(a.ProjectReference.Name, b.ProjectReference.Name)
}
