package main

import (
	"io"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// env holds the development switches (FORMULIX_* environment variables).
type env struct {
	dry        bool
	installed  bool
	background bool // started by the login entry: no window at start
	tick       time.Duration
	open       string
	script     string
	base       time.Time // FORMULIX_NOW
	speed      float64   // FORMULIX_SPEED
	started    time.Time
}

func readEnv() env {
	e := env{
		dry:     os.Getenv("FORMULIX_DRY") == "1",
		tick:    30 * time.Second,
		open:    os.Getenv("FORMULIX_OPEN"),
		script:  os.Getenv("FORMULIX_SCRIPT"),
		speed:   1,
		started: time.Now(),
	}
	for _, a := range os.Args[1:] {
		if a == "--background" {
			e.background = true
		}
	}
	if exe, err := os.Executable(); err == nil {
		if r, err := filepath.EvalSymlinks(exe); err == nil {
			exe = r
		}
		e.installed = strings.HasPrefix(exe, "/Applications/")
	}
	if v := os.Getenv("FORMULIX_TICK"); v != "" {
		if d, err := time.ParseDuration(v); err == nil && d > 0 {
			e.tick = d
		}
	}
	if v := os.Getenv("FORMULIX_NOW"); v != "" {
		if t, err := time.ParseInLocation("2006-01-02T15:04:05", v, time.Local); err == nil {
			e.base = t
		} else {
			log.Printf("env bad FORMULIX_NOW=%q", v)
		}
	}
	if v := os.Getenv("FORMULIX_SPEED"); v != "" && !e.base.IsZero() {
		if f, err := strconv.ParseFloat(v, 64); err == nil && f > 0 {
			e.speed = f
		}
	}
	return e
}

// now is the app clock: real time, or FORMULIX_NOW running at FORMULIX_SPEED.
func (e env) now() time.Time {
	if e.base.IsZero() {
		return time.Now()
	}
	elapsed := time.Since(e.started)
	return e.base.Add(time.Duration(float64(elapsed) * e.speed))
}

// quiet reports whether permission requests and login registration must be
// skipped: dry runs and builds outside /Applications.
func (e env) quiet() bool { return e.dry || !e.installed }

// setupLog writes the log to standard error and to a file: the data folder
// when FORMULIX_DATA_DIR is set, else ~/Library/Logs/Formulix/formulix.log.
func setupLog() string {
	var path string
	if d := os.Getenv("FORMULIX_DATA_DIR"); d != "" {
		path = filepath.Join(d, "formulix.log")
	} else if home, err := os.UserHomeDir(); err == nil {
		path = filepath.Join(home, "Library", "Logs", "Formulix", "formulix.log")
	}
	log.SetFlags(log.Ldate | log.Ltime)
	if path == "" {
		return ""
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return ""
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return ""
	}
	log.SetOutput(io.MultiWriter(os.Stderr, f))
	return path
}

// homeRel shortens paths under $HOME to ~/… for display.
func homeRel(p string) string {
	home, err := os.UserHomeDir()
	if err == nil && home != "" && strings.HasPrefix(p, home) {
		return "~" + strings.TrimPrefix(p, home)
	}
	return p
}
