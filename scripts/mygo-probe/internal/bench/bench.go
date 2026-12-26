// Package bench drives the same synthetic button updates in both probes.
// Drawing callbacks measure application work only. SCREEN mode allows an
// external observer of the display to measure pixel changes.
package bench

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"
)

type Runner struct {
	hz                int
	capture, screen   bool
	draws, step, last int
	sent              time.Time
	lat               []float64
	ready             chan struct{}
}

func New() (*Runner, error) {
	r := &Runner{
		hz:      60,
		capture: os.Getenv("CAP") != "",
		screen:  os.Getenv("SCREEN") != "",
		ready:   make(chan struct{}),
	}
	if r.capture && r.screen {
		return nil, fmt.Errorf("CAP and SCREEN cannot be combined")
	}
	if value := os.Getenv("HZ"); value != "" {
		hz, err := strconv.Atoi(value)
		if err != nil || hz < 1 || hz > 240 {
			return nil, fmt.Errorf("HZ must be an integer between 1 and 240")
		}
		r.hz = hz
	}
	return r, nil
}

// Painted records the completion of one draw callback on the UI thread.
func (r *Runner) Painted() {
	r.draws++
	if r.draws == 1 {
		close(r.ready)
	}
	if r.step != r.last {
		r.last = r.step
		r.lat = append(r.lat, float64(time.Since(r.sent).Microseconds())/1000)
	}
}

type processUsage struct {
	cpu     time.Duration
	rssKiB  int
	clients int
	engines map[string]int64
}

func usage() processUsage {
	var ru syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &ru)
	u := processUsage{
		cpu:     time.Duration(ru.Utime.Nano() + ru.Stime.Nano()),
		engines: make(map[string]int64),
	}
	if data, err := os.ReadFile("/proc/self/status"); err == nil {
		for _, line := range strings.Split(string(data), "\n") {
			if strings.HasPrefix(line, "VmRSS:") {
				fmt.Sscanf(line, "VmRSS: %d", &u.rssKiB)
			}
		}
	}
	files, _ := filepath.Glob("/proc/self/fdinfo/*")
	seen := map[string]bool{}
	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			continue
		}
		text := string(data)
		var id string
		for _, line := range strings.Split(text, "\n") {
			fields := strings.Fields(line)
			if len(fields) >= 2 && fields[0] == "drm-client-id:" {
				id = fields[1]
				break
			}
		}
		if id == "" || seen[id] {
			continue
		}
		seen[id] = true
		u.clients++
		for _, line := range strings.Split(text, "\n") {
			fields := strings.Fields(line)
			if len(fields) != 3 || fields[2] != "ns" || !strings.HasPrefix(fields[0], "drm-engine-") {
				continue
			}
			value, err := strconv.ParseInt(fields[1], 10, 64)
			if err == nil {
				u.engines[fields[0]] += value
			}
		}
	}
	return u
}

func reportGPU(start, end processUsage, elapsed time.Duration) {
	if start.clients == 0 && end.clients == 0 {
		fmt.Print("gpu no DRM clients ")
		return
	}
	var keys []string
	for name, value := range end.engines {
		if prior, ok := start.engines[name]; ok && value >= prior {
			keys = append(keys, name)
		}
	}
	if len(keys) == 0 {
		fmt.Print("gpu counters unavailable ")
		return
	}
	slices.Sort(keys)
	for _, name := range keys {
		fmt.Printf("%s %.3f%% ", name, float64(end.engines[name]-start.engines[name])/float64(elapsed)*100)
	}
}

// Run starts once the first draw completes. All state shared with drawing is
// accessed on the UI thread through post.
func (r *Runner) Run(post func(func()), update func(int), quit func()) error {
	select {
	case <-r.ready:
	case <-time.After(5 * time.Second):
		return fmt.Errorf("overlay did not draw within five seconds")
	}
	time.Sleep(500 * time.Millisecond)
	syncUI := func(f func()) {
		done := make(chan struct{})
		post(func() { f(); close(done) })
		<-done
	}
	if r.screen {
		for i := 1; i <= 36; i++ {
			time.Sleep(120 * time.Millisecond)
			t := time.Now()
			post(func() { r.step = i; r.sent = t; update(i) })
			fmt.Println("sample", i, t.UnixNano())
		}
		time.Sleep(200 * time.Millisecond)
		post(quit)
		return nil
	}
	if r.capture {
		fmt.Println("capture")
		time.Sleep(800 * time.Millisecond)
		syncUI(func() { update(1) })
		fmt.Println("release")
		time.Sleep(800 * time.Millisecond)
		post(quit)
		return nil
	}
	n := r.hz * 3
	var startDraw int
	syncUI(func() { startDraw = r.draws })
	a := usage()
	idleStart := time.Now()
	time.Sleep(time.Second)
	syncUI(func() { fmt.Println("idle draws", r.draws-startDraw); startDraw = r.draws })
	idleElapsed := time.Since(idleStart)
	b := usage()
	start := time.Now()
	for i := 1; i <= n; i++ {
		time.Sleep(time.Until(start.Add(time.Duration(i) * time.Second / time.Duration(r.hz))))
		t := time.Now()
		post(func() { r.step = i; r.sent = t; update(i) })
	}
	time.Sleep(80 * time.Millisecond)
	syncUI(func() {
		elapsed := time.Since(start)
		c := usage()
		reportGPU(b, c, elapsed)
		fmt.Printf("hz %d idleCPU %.2f cpu %.2f rssMiB %.1f callbacks %d samples %d/%d ",
			r.hz, float64(b.cpu-a.cpu)/float64(idleElapsed)*100, float64(c.cpu-b.cpu)/float64(elapsed)*100,
			float64(c.rssKiB)/1024, r.draws-startDraw, len(r.lat), n)
		slices.Sort(r.lat)
		if len(r.lat) > 0 {
			fmt.Printf("p50 %.3f p95 %.3f ms", r.lat[len(r.lat)/2], r.lat[(len(r.lat)*95-1)/100])
		}
		fmt.Println()
	})
	post(quit)
	return nil
}
