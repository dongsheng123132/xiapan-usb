package main

import (
	"runtime"
	"testing"
)

func TestBuiltinToolIDsAreAcceptedAndPlatformFiltered(t *testing.T) {
	for _, id := range builtinToolIDs() {
		if err := requireBuiltinTool(id); err != nil {
			t.Errorf("%s: %v", id, err)
		}
	}
	for _, tool := range portableTools() {
		if tool.Platform != runtime.GOOS+"/"+runtime.GOARCH && requireBuiltinTool(tool.ID) == nil {
			t.Errorf("foreign tool accepted: %s", tool.ID)
		}
	}
}
