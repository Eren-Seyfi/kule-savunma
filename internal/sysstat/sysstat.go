// Package sysstat, oyun sürecinin kaynak kullanımını ölçer: işlemci süresi
// ve bellek. Ölçüm her işletim sisteminde farklı yapılır; ayrıntılar
// sysstat_<işletim sistemi>.go dosyalarında.
package sysstat

import (
	"runtime"
	"time"
)

// Sample, bir ölçüm anı.
type Sample struct {
	At  time.Time
	CPU time.Duration // sürecin o ana kadar harcadığı toplam işlemci süresi
}

// Now, şu anın ölçümü.
func Now() Sample { return Sample{At: time.Now(), CPU: cpuTime()} }

// CPUPercent, iki ölçüm arasında sürecin kullandığı işlemci payı (%),
// bilgisayarın bütün çekirdeklerine oranla (Görev Yöneticisi gibi):
// tek çekirdeği tam dolduran program 8 çekirdekli makinede %12.5 görünür.
func CPUPercent(from, to Sample) float64 {
	wall := to.At.Sub(from.At)
	if wall <= 0 {
		return 0
	}
	return 100 * float64(to.CPU-from.CPU) / float64(wall) / float64(runtime.NumCPU())
}

// Memory, sürecin kullandığı bellek (bayt) ve bunun işletim sisteminin
// gördüğü gerçek değer mi (exact = true) yoksa sadece Go'nun kendi tuttuğu bellek mi
// (false) olduğu.
func Memory() (bytes uint64, exact bool) {
	if b, ok := residentMemory(); ok {
		return b, true
	}
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	return m.Sys, false
}
