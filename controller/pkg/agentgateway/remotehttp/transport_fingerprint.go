package remotehttp

import "github.com/rickmwas/t-aegis/controller/api/v1alpha1/taegis"

type TransportFingerprint struct {
	// Zero value means strict/default verification.
	Verification taegis.InsecureTLSMode `json:"verification,omitempty"`
	ServerName   string                       `json:"serverName,omitempty"`
	CABundleHash string                       `json:"caBundleHash,omitempty"`
	NextProtos   []string                     `json:"nextProtos,omitempty"`
}
