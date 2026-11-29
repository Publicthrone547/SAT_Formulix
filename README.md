# Formulix

A macOS menu bar app that drills the SAT formulas for area, perimeter, circumference, volume and surface area.

It has two sections. In Choose it asks one formula at a time with four numbered answers. In Write you type the formula yourself, such as `4/3pir^3`, and it is checked by value, so `4/3*π*r³` counts too. Press 1–4, read the verdict, then choose when that formula comes back: 1 minute, 10 minutes, 1 day, 3 days, a week, a month, or any time you like. A sensible choice is already selected, so one key is enough. Every formula is open from day one; "Go through all" runs through the whole deck in one go. The menu bar shows how many formulas are due, its panel has Study now and the reminder controls, and a notification says so between the hours you set.

The 61 formulas are a board: answering a formula lights its cell, and the longer you hold it the brighter it gets. The goal is a fully lit board.

The deck has 61 cards. Every card is a formula needed by at least one of 716 unique geometry questions from real Digital SAT forms; cards needed by five or more are marked "Very common". Wrong answers are the real slips: the diameter used as the radius, a missing ½ or ⅓, the slant height used as the height.

## Use

| Key | In a question | After answering |
| --- | --- | --- |
| 1–4 | choose an answer | choose a repeat interval by position |
| ← → | previous or next question | move between intervals |
| ⌘[ and ⌘] | previous or next question | previous question, or confirm and go on |
| T | open or close the tasks with this formula | the same |
| O | | another interval |
| Enter or Space | | confirm and go on |
| Z | undo the previous answer | undo the previous answer |
| Esc | close the tasks, or leave the session | the same |

Formulix opens at login (without a window) unless you turn that off in Settings. Progress is saved in `~/Library/Application Support/Formulix/state.json` after every answer. The log is `~/Library/Logs/Formulix/formulix.log`.

## Build

Needs macOS 14 or later on Apple silicon, Go 1.27, Node 26 and the Wails v3 CLI (`wails3`, v3.0.0-beta.30) on `PATH`.

```sh
make app       # builds bin/Formulix.app
make install   # replaces /Applications/Formulix.app and starts it
make test      # Go and frontend tests
make check     # gofmt, then the tests
```

To work on the interface in a browser without the app: `cd frontend && npm run dev:mock`, then open `http://127.0.0.1:9247/`. Add `?state=question`, `right`, `wrong`, `reverse`, `end` or `first`, or `?view=library` or `settings`.

For a test run that never touches real progress or sends real notifications, set `FORMULIX_DATA_DIR` to an empty folder and `FORMULIX_DRY=1`. `FORMULIX_NOW`, `FORMULIX_SPEED`, `FORMULIX_TICK` and `FORMULIX_SCRIPT` drive a fast clock and scripted commands; see `clock.go` and `shell.go`.

## The deck

The cards are YAML in `content/`: `topics.yaml` and one file per topic in `content/deck/`. After changing them, run `make deck`. It checks every card (ids, answers, tiers, figures, families), renders the math with KaTeX and writes `internal/deck/deck.json`, which the app embeds. Commit both.

### Tasks

`content/tasks.yaml` says which tasks of a question bank use which formula, by question key only. `make tasks` reads the bank on this Mac (`FORMULIX_BANK`, by default `~/projects/gujurly_sat`), renders those tasks and writes `tasks.json` next to `state.json`. The app reads that file when it is there and picks up a new one without a restart. The tasks themselves are never committed or built into the app; without the file there is simply no Tasks tab.

A card id is where its progress is stored, so an id is never renamed or reused.
