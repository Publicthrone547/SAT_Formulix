package main

// AppService is bound to the frontend.
type AppService struct{ sh *Shell }

func (a *AppService) Snapshot() Snapshot { return a.sh.Snapshot() }
