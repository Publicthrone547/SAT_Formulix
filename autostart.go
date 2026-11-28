package main

import (
	"log"
	"os"
	"path/filepath"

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

// Launch at login is a LaunchAgent that starts the app with --background,
// so logging in puts Formulix in the menu bar and the Dock without opening
// its window over whatever is on screen. (A login item registered through
// SMAppService starts the app without arguments, which opened the window;
// such a registration from an older version is removed.)

// syncAutostart reads the login registration into the system view and
// brings it in line with the setting.
func (s *Shell) syncAutostart() {
	if s.env.quiet() {
		log.Printf("autostart skipped installed=%v dry=%v", s.env.installed, s.env.dry)
		return
	}
	s.mu.Lock()
	want := s.st.Settings.LaunchAtLogin
	s.mu.Unlock()
	st, err := s.app.Autostart.Status()
	log.Printf("autostart launchagent=%v loginitem=%v strategy=%s err=%v", launchAgentExists(), st.Enabled, st.Strategy, err)
	if (st.Enabled && st.Strategy == "smappservice") || launchAgentExists() != want {
		s.setLaunchAtLogin(want)
		return
	}
	s.setSys(func(v *core.SystemView) { v.LaunchAtLogin = launchAgentExists() })
}

// setLaunchAtLogin writes or removes the LaunchAgent.
func (s *Shell) setLaunchAtLogin(on bool) {
	if s.env.quiet() {
		log.Printf("autostart set=%v skipped installed=%v dry=%v", on, s.env.installed, s.env.dry)
		return
	}
	if st, _ := s.app.Autostart.Status(); st.Enabled && st.Strategy == "smappservice" {
		if err := s.app.Autostart.Disable(); err != nil {
			log.Printf("autostart loginitem disable err=%q", err)
		}
	}
	if on {
		if err := writeLaunchAgent(); err != nil {
			log.Printf("autostart launchagent err=%q", err)
		}
	} else {
		removeLaunchAgent()
	}
	log.Printf("autostart set=%v launchagent=%v", on, launchAgentExists())
	s.setSys(func(v *core.SystemView) { v.LaunchAtLogin = launchAgentExists() })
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
