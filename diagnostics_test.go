package main

import (
	"strings"
	"testing"
)

func TestInspectProcessesPowerShellScript(t *testing.T) {
	if !strings.Contains(windowsProcessesScript, `[Console]::OutputEncoding=[Text.UTF8Encoding]::new($false)`) {
		t.Fatal("UTF-8 probe")
	}
	if !strings.Contains(windowsProcessesScript, "ConvertTo-Json -InputObject @(Get-Process") {
		t.Fatal("array probe")
	}
	if !strings.Contains(windowsProcessesScript, "Sort-Object WorkingSet64") {
		t.Fatal("sorting probe")
	}
}
