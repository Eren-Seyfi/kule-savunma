package sysstat

import (
	"testing"
	"time"
)

func TestCPUAndMemory(t *testing.T) {
	a := Now()
	for end := time.Now().Add(50 * time.Millisecond); time.Now().Before(end); {
	} // biraz işlemci harca
	b := Now()
	if p := CPUPercent(a, b); p <= 0 || p > 100.5 {
		t.Errorf("işlemci payı %%%.1f, 0..100 arası olmalı", p)
	}
	if CPUPercent(b, b) != 0 {
		t.Error("sıfır süre için pay 0 olmalı")
	}
	if m, _ := Memory(); m < 1<<20 {
		t.Errorf("bellek %d bayt, gerçekçi değil", m)
	}
}
