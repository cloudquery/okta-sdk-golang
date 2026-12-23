package okta

import (
	"encoding/json"
	"testing"
)

const idProofingIdentityProviderWithoutJwks = `[{"id":"0oa2","name":"ID proofing","type":"IDV_PERSONA","status":"ACTIVE","protocol":{"type":"ID_PROOFING","endpoints":{"authorization":{"url":"https://idv.example.com/authorize","binding":"HTTP-REDIRECT"}},"scopes":["openid"]}}]`

func TestListIdentityProvidersIdProofingWithoutJwks(t *testing.T) {
	var items []IdentityProvider
	if err := json.Unmarshal([]byte(idProofingIdentityProviderWithoutJwks), &items); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	if len(items) != 1 {
		t.Fatalf("got %d items, want 1", len(items))
	}
	protocol := items[0].Protocol.ProtocolIdVerification
	if protocol == nil {
		t.Fatal("ProtocolIdVerification is nil")
	}
	endpoints := protocol.GetEndpoints()
	if _, ok := endpoints.GetJwksOk(); ok {
		t.Fatal("jwks is set, want unset")
	}
	authorization, ok := endpoints.GetAuthorizationOk()
	if !ok {
		t.Fatal("authorization is unset")
	}
	if got := authorization.GetUrl(); got != "https://idv.example.com/authorize" {
		t.Fatalf("authorization url = %q, want https://idv.example.com/authorize", got)
	}
}
