package main

import "log"

// syncAutostart reads the login registration into the system view.
func (s *Shell) syncAutostart() {}

// setLaunchAtLogin registers or removes the login item.
func (s *Shell) setLaunchAtLogin(on bool) {
	log.Printf("autostart set=%v skipped (not built yet)", on)
}
