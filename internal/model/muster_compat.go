package model

import (
	"encoding/json"

	"github.com/cgilbert61/G1-Muster/pkg/muster"
)

// Re-export G1-Muster public contract types so estate-factory cannot drift from Muster.
type (
	MusterScopeDeclaration = muster.ScopeDeclaration
	MusterHostScope        = muster.HostScope
	MusterNetworkScope     = muster.NetworkScope
	MusterEndpointTarget   = muster.EndpointTarget
	MusterCloudScope       = muster.CloudScope
	MusterFinding          = muster.Finding
	MusterPosturePayload   = muster.PosturePayload
	MusterDSSEEnvelope     = muster.DSSEEnvelope
	MusterClassCounts      = muster.ClassCounts
	MusterExposureCounts   = muster.ExposureCounts
)

// ContainerTarget mirrors G1-Muster's internal model.ContainerScope so we can populate
// muster.ScopeDeclaration.Containers cleanly without modifying G1-Muster.
type ContainerTarget struct {
	ID    string   `json:"id"`
	Name  string   `json:"name"`
	Paths []string `json:"paths,omitempty"`
}

// AttachContainers populates ScopeDeclaration.Containers via a typed JSON round-trip
// so we never need to modify G1-Muster's pkg/muster exports.
func AttachContainers(scope *MusterScopeDeclaration, containers []ContainerTarget) error {
	if len(containers) == 0 {
		return nil
	}
	raw, err := json.Marshal(containers)
	if err != nil {
		return err
	}
	return json.Unmarshal(raw, &scope.Containers)
}
