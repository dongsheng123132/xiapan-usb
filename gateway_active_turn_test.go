package main

import "testing"

func TestCredentialRestartDeferredOnlyWhileTurnActive(t *testing.T) {
	g := &picoGatewayRuntime{}
	if credentialRestartDeferred(g) {
		t.Fatal("idle gateway deferred restart")
	}
	g.activeTurns.Store(1)
	if !credentialRestartDeferred(g) {
		t.Fatal("active gateway did not defer restart")
	}
	g.activeTurns.Store(0)
	if credentialRestartDeferred(g) {
		t.Fatal("completed turn still deferred restart")
	}
}
