// Package profiling hooks the game up to pprof and to the telemetry recorder.
//
// A Session is configured with environment variables, so the game needs no flags:
//
//	LUNAR_FEVER_PPROF=localhost:6060   serve pprof and telemetry over http while the game runs
//	LUNAR_FEVER_PROFILE_DIR=dir        on exit, write cpu.pprof, heap.pprof, allocs.pprof, and telemetry.txt to dir
//	LUNAR_FEVER_CPUPROFILE=file        on exit, write a cpu profile to file, without recording telemetry
//	LUNAR_FEVER_MEMPROFILE=file        on exit, write an allocation profile to file, without recording telemetry
//	LUNAR_FEVER_PROFILE_SECONDS=30     exit on its own once the session has run this long
//	LUNAR_FEVER_TELEMETRY=1            record telemetry without either of the above, and print it on exit
//
// Nothing is recorded, served, or written unless one of them is set.
package profiling

import (
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/pprof"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	runtimepprof "runtime/pprof"
	"strconv"
	"sync/atomic"
	"time"

	"github.com/efritz/lunar-fever/internal/engine/core/telemetry"
)

// Options says what a Session does. The zero value does nothing.
type Options struct {
	// Addr is where to serve pprof and telemetry over http, such as localhost:6060.
	Addr string

	// Dir is a directory to write the cpu, heap, and allocation profiles and the telemetry
	// report to when the session stops.
	Dir string

	// CPUProfile and MemProfile are files to write the cpu profile and the allocation
	// profile to when the session stops, for callers that want them somewhere other than Dir.
	CPUProfile string
	MemProfile string

	// Telemetry records telemetry and prints it to stderr when the session stops, even when
	// nothing else is asked for. Serving over http or writing to Dir records it as well, but
	// CPUProfile and MemProfile alone do not, so that a profile used to guide optimization
	// does not include the cost of measuring.
	Telemetry bool

	// Duration is how long ShouldStop waits before it says to stop. Zero means forever.
	Duration time.Duration

	// HandleInterrupt makes an interrupt (control-C) something ShouldStop reports instead of
	// ending the process outright, so the caller can stop cleanly and still write profiles.
	// Only a caller that checks ShouldStop should ask for it.
	HandleInterrupt bool
}

// OptionsFromEnv reads Options from the environment.
func OptionsFromEnv() (Options, error) {
	opts := Options{
		Addr:       os.Getenv("LUNAR_FEVER_PPROF"),
		Dir:        os.Getenv("LUNAR_FEVER_PROFILE_DIR"),
		CPUProfile: os.Getenv("LUNAR_FEVER_CPUPROFILE"),
		MemProfile: os.Getenv("LUNAR_FEVER_MEMPROFILE"),
		Telemetry:  os.Getenv("LUNAR_FEVER_TELEMETRY") != "",
	}

	// A value that only says yes turns serving on at the usual place, and any other is taken
	// as the address to listen on. The server exposes the process, so the usual place is on
	// the loopback interface.
	if opts.Addr == "1" || opts.Addr == "true" {
		opts.Addr = "localhost:6060"
	}

	if value := os.Getenv("LUNAR_FEVER_PROFILE_SECONDS"); value != "" {
		seconds, err := strconv.ParseFloat(value, 64)
		if err != nil || seconds < 0 {
			return Options{}, fmt.Errorf("LUNAR_FEVER_PROFILE_SECONDS must be a number of seconds: %q", value)
		}

		opts.Duration = time.Duration(seconds * float64(time.Second))
	}

	return opts, nil
}

// Active reports whether the options ask for anything.
func (o Options) Active() bool {
	return o.Addr != "" || o.Dir != "" || o.CPUProfile != "" || o.MemProfile != "" || o.Telemetry
}

// Session is profiling in progress.
type Session struct {
	opts      Options
	deadline  time.Time
	recording bool
	interrupt atomic.Bool
	signals   chan os.Signal
	server    *http.Server
	cpuFile   *os.File
}

// Start begins profiling as the options ask. Stop must be called to write the results.
func Start(opts Options) (*Session, error) {
	session := &Session{opts: opts}
	if !opts.Active() {
		return session, nil
	}

	if opts.Duration > 0 {
		session.deadline = time.Now().Add(opts.Duration)
	}

	if opts.Dir != "" {
		if err := os.MkdirAll(opts.Dir, 0o755); err != nil {
			return nil, err
		}
		if opts.CPUProfile == "" {
			opts.CPUProfile = filepath.Join(opts.Dir, "cpu.pprof")
		}
		session.opts = opts
	}

	// The default samples one allocation in every 512KB, which for a game that allocates
	// a few megabytes a second leaves an allocation profile with almost nothing in it.
	if opts.Dir != "" || opts.MemProfile != "" || opts.Addr != "" {
		runtime.MemProfileRate = 4096
	}

	if opts.Telemetry || opts.Addr != "" || opts.Dir != "" {
		session.recording = true
		telemetry.Enable()
	}

	if opts.CPUProfile != "" {
		file, err := os.Create(opts.CPUProfile)
		if err != nil {
			return nil, err
		}
		if err := runtimepprof.StartCPUProfile(file); err != nil {
			file.Close()
			return nil, err
		}
		session.cpuFile = file
	}

	if opts.Addr != "" {
		listener, err := net.Listen("tcp", opts.Addr)
		if err != nil {
			session.stopCPUProfile()
			return nil, err
		}

		session.server = &http.Server{Handler: newHandler()}
		go session.server.Serve(listener)
		fmt.Fprintf(os.Stderr, "profiling: pprof and telemetry at http://%s/debug/\n", listener.Addr())
	}

	// A game stopped from the terminal should still write its profiles. The loop runs on a
	// thread of its own, so the handler only asks it to stop.
	if opts.HandleInterrupt {
		session.signals = make(chan os.Signal, 1)
		signal.Notify(session.signals, os.Interrupt)
		go func() {
			if _, ok := <-session.signals; ok {
				session.interrupt.Store(true)
			}
		}()
	}

	return session, nil
}

// ShouldStop reports whether the session has run for as long as it was asked to or has been
// interrupted. The game loop checks it once an update.
func (s *Session) ShouldStop() bool {
	if s == nil {
		return false
	}

	return s.interrupt.Load() || (!s.deadline.IsZero() && time.Now().After(s.deadline))
}

// Stop ends the session and writes what it collected.
func (s *Session) Stop() error {
	if s == nil || !s.opts.Active() {
		return nil
	}

	if s.signals != nil {
		signal.Stop(s.signals)
		close(s.signals)
	}
	s.stopCPUProfile()
	if s.server != nil {
		s.server.Close()
	}

	var firstErr error
	keep := func(err error) {
		if firstErr == nil {
			firstErr = err
		}
	}

	memProfile := s.opts.MemProfile
	if s.opts.Dir != "" {
		keep(writeProfile("heap", filepath.Join(s.opts.Dir, "heap.pprof")))
		memProfile = filepath.Join(s.opts.Dir, "allocs.pprof")
	}
	if memProfile != "" {
		keep(writeProfile("allocs", memProfile))
	}

	if s.recording {
		telemetry.Disable()
		snapshot := telemetry.Take()

		if s.opts.Dir != "" {
			keep(writeTo(filepath.Join(s.opts.Dir, "telemetry.txt"), func(w io.Writer) error { snapshot.WriteText(w); return nil }))
			keep(writeTo(filepath.Join(s.opts.Dir, "telemetry.json"), snapshot.WriteJSON))
		} else {
			// Without a place to put the report, print it
			snapshot.WriteText(os.Stderr)
		}
	}

	return firstErr
}

func (s *Session) stopCPUProfile() {
	if s.cpuFile != nil {
		runtimepprof.StopCPUProfile()
		s.cpuFile.Close()
		s.cpuFile = nil
	}
}

// writeProfile writes the named runtime profile to a file. Both memory profiles are only as
// recent as the last garbage collection, so one is forced first.
func writeProfile(name, path string) error {
	runtime.GC()

	return writeTo(path, func(w io.Writer) error {
		return runtimepprof.Lookup(name).WriteTo(w, 0)
	})
}

func writeTo(path string, write func(io.Writer) error) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}

	if err := write(file); err != nil {
		file.Close()
		return err
	}

	return file.Close()
}

// newHandler serves the pprof endpoints under /debug/pprof/ and telemetry at /debug/telemetry:
//
//	/debug/telemetry               text table of where time goes
//	/debug/telemetry?format=json   the same as json
//	/debug/telemetry?reset=1       start a new window after answering
func newHandler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/debug/pprof/", pprof.Index)
	mux.HandleFunc("/debug/pprof/cmdline", pprof.Cmdline)
	mux.HandleFunc("/debug/pprof/profile", pprof.Profile)
	mux.HandleFunc("/debug/pprof/symbol", pprof.Symbol)
	mux.HandleFunc("/debug/pprof/trace", pprof.Trace)
	mux.HandleFunc("/debug/telemetry", func(w http.ResponseWriter, r *http.Request) {
		snapshot := telemetry.Take()
		if r.URL.Query().Get("reset") != "" {
			defer telemetry.Reset()
		}

		if r.URL.Query().Get("format") == "json" {
			w.Header().Set("Content-Type", "application/json")
			snapshot.WriteJSON(w)
			return
		}

		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		snapshot.WriteText(w)
	})
	mux.HandleFunc("/debug/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "/debug/pprof/\n/debug/telemetry[?format=json][&reset=1]")
	})

	return mux
}
