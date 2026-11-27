package main

import (
	"log"
	"os"
	"path/filepath"

	"github.com/wailsapp/wails/v3/pkg/application"

	"github.com/Publicthrone547/SAT_Formulix/internal/core"
)

// The login entry starts the app without a window.
const launchAgentPlist = `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict>
  <key>Label</key><string>io.github.publicthrone547.formulix</string>
  <key>ProgramArguments</key><array>
    <string>/Applications/Formulix.app/Contents/MacOS/Formulix</string>
    <string>--background</string>
  </array>
  <key>RunAtLoad</key><true/>
  <key>KeepAlive</key><false/>
  <key>LimitLoadToSessionType</key><string>Aqua</string>
  <key>ProcessType</key><string>Interactive</string>
</dict></plist>
`

// syncAutostart reads the login registration into the system view, and
// brings it in line with the setting when the two differ.
func (s *Shell) syncAutostart() {
	if s.env.quiet() {
		log.Printf("autostart skipped installed=%v dry=%v", s.env.installed, s.env.dry)
		return
	}
	st, err := s.app.Autostart.Status()
	log.Printf("autostart enabled=%v strategy=%s path=%s err=%v", st.Enabled, st.Strategy, st.Path, err)
	s.mu.Lock()
	want := s.st.Settings.LaunchAtLogin
	s.mu.Unlock()
	if err == nil && st.Enabled != want {
		s.setLaunchAtLogin(want)
		return
	}
	s.setSys(func(v *core.SystemView) { v.LaunchAtLogin = st.Enabled })
}

// setLaunchAtLogin registers or removes the login item.
func (s *Shell) setLaunchAtLogin(on bool) {
	if s.env.quiet() {
		log.Printf("autostart set=%v skipped installed=%v dry=%v", on, s.env.installed, s.env.dry)
		return
	}
	if on {
		err := s.app.Autostart.EnableWithOptions(application.AutostartOptions{Arguments: []string{"--background"}})
		if err != nil {
			log.Printf("autostart enable err=%q; writing a LaunchAgent", err)
			if err := writeLaunchAgent(); err != nil {
				log.Printf("autostart launchagent err=%q", err)
			}
		}
	} else {
		if err := s.app.Autostart.Disable(); err != nil {
			log.Printf("autostart disable err=%q", err)
		}
		removeLaunchAgent()
	}
	st, err := s.app.Autostart.Status()
	log.Printf("autostart set=%v enabled=%v strategy=%s err=%v", on, st.Enabled, st.Strategy, err)
	s.setSys(func(v *core.SystemView) { v.LaunchAtLogin = st.Enabled || (on && launchAgentExists()) })
	s.push(s.Snapshot())
}

func launchAgentPath() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, "Library", "LaunchAgents", bundleID+".plist")
}

func writeLaunchAgent() error {
	p := launchAgentPath()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	log.Printf("autostart launchagent path=%s", p)
	return os.WriteFile(p, []byte(launchAgentPlist), 0o644)
}

func removeLaunchAgent() {
	if launchAgentExists() {
		_ = os.Remove(launchAgentPath())
	}
}

func launchAgentExists() bool {
	_, err := os.Stat(launchAgentPath())
	return err == nil
}
