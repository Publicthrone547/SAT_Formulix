# Changelog

## 3.3.0 (2026-11-29)

- The interface is in English only. The EN and RU switch and the language setting are gone.

## 3.2.0 (2026-11-29)

- Tasks: a tab at the right edge of a question (or T) opens the real tasks that use its formula in a panel beside it. One task at a time, with its figure, and it checks your answer. Nothing in the panel changes when a formula comes back.
- The tasks come from a question bank on this Mac. `make tasks` puts them in the data folder; they are neither in the repository nor in the app.
- Back and forward between the questions of a session: the arrows in the header, ← → while a question is open, ⌘[ and ⌘] anywhere. A question you pass over stays open and comes up again before the session ends; an answered one can be looked at again.

## 3.1.1 (2026-11-29)

- Write: when a formula has θ, the line under the field says to type it as theta.

## 3.1.0 (2026-11-29)

- 28 more formulas, each needed by at least one real question in the bank's Area and volume section or by area and perimeter questions elsewhere: perimeters of a square and of triangles, parallelogram, semicircle, path, square prism and square pyramid, rectangular pyramid, volumes from a diameter, a cylinder from its circumference, shapes inside each other, and how perimeter, area, surface area and volume scale in similar figures. 61 cards in all.
- Not added, because no question needs them: the surface area of a sphere, the area of a sector, the area of a trapezoid.

## 3.0.0 (2026-11-29)

- Only the formulas for area, perimeter, circumference, arc length, volume and surface area are left: 33 cards in three topics. Pythagorean triples, trigonometry values, angles, similarity, scale, circle equations, slant heights and diagonals are gone, and so are the notes. Progress on the formulas that stay is kept.
- Every formula that is left can be written as well as chosen.

## 2.2.3 (2026-11-28)

- Back to how 2.1.1 worked: Formulix lives in the menu bar without a Dock icon, its window opens over the app in front, and opening at login is the system login item again. The changes of 2.2.0 to 2.2.2 are undone.

## 2.2.2 (2026-11-28)

- The window is back to how 2.2.0 had it: it stays in its place among the other windows, and the green button puts it full screen in its own Space. It no longer comes over full-screen apps.

## 2.2.1 (2026-11-28)

- When you open Formulix (Dock, menu bar, a notification, Cmd-Tab), its window comes to the screen you are on and stands over the app in front, full-screen apps included, instead of switching to another desktop. It still never opens on its own. The green button now fills the screen in place.

## 2.2.0 (2026-11-28)

- Formulix is a regular app now: it has a Dock icon and is in Cmd-Tab, and its window stays in its place among the other windows instead of appearing over them. The green button puts it full screen in its own Space.
- Opening at login no longer opens the window: Formulix starts in the menu bar and the Dock. Click either to open it. The old login item is replaced on first start.

## 2.1.1 (2026-11-28)

- The EN / RU switch is also in the top bar of a session, so the language can change mid-question. The question, the chosen answer and the selected repeat stay as they were, and Enter still confirms.

## 2.1.0 (2026-11-28)

- The interface in Russian: an EN / RU switch in the top bar and in Settings. Formula names, topics, prompts, explanations and notes stay in English, as on the SAT. Reminders, their buttons and the menu bar menu follow the language.
- After a note, "Repeat in 1 day" is selected instead of "Don't repeat".

## 2.0.1 (2026-11-28)

- A session no longer starts the same way every time. With the order "Shuffled", the formulas that are due come in random order instead of most overdue first, the new ones are fully shuffled, and "ahead" draws ten from the twenty soonest. Two sessions in a row never open with the same formula.
- The order "By topic" is the fixed one: due formulas most overdue first, new ones in deck order.

## 2.0.0 (2026-11-28)

A new design.

- The window is dark and stays one colour. Nothing changes colour by topic any more.
- The interface fills the whole window at any size, from 760 × 600 to full screen; type and answer tiles scale with it.
- The board: all 169 formulas as a 13 × 13 square. A formula you answer lights its cell, and the longer you hold it the brighter it gets. Click a cell to open its formula.
- Pick a topic on Today to narrow both Choose and Write to it.
- A session shows right answers in a row and the board filling as you go, and ends with how many new cells were lit.
- Today shows days in a row, answers today and the share that were right. C and W start Choose and Write.
- A new app icon and menu bar icon.

## 1.2.0 (2026-11-28)

- Two sections on Today: Choose (pick the formula out of four) and Write (type it yourself).
- Write: type a formula as plain text, such as 4/3pir^3, sqrt(h^2+(s/2)^2) or 1/2bh; π, θ, √ and ² work too. It is set in KaTeX as you type and checked by value, so any correct form counts. A typo or a letter that is not in the formula is pointed out without counting as an answer. 112 of the 169 cards can be written.
- Formulix opens at login by default, without a window; an older installation is switched to that on update.

## 1.1.0 (2026-11-28)

- Every formula, not 15 a day: new formulas per day now defaults to all of them, and progress saved by 1.0.0 is moved to that.
- "Go through all": one run through every formula, whatever its schedule, with the score at the end.
- Colour: every topic has its own colour, on its row, its bubbles, the header band of a question and the window around it.
- Reminders on Today and in Settings: when the next one comes, on or off, snooze or resume, how often, between which hours, and a test reminder.
- A panel under the menu bar item: the due count, Study now, Go through all, progress and the reminder controls.
- Today shows how many formulas are known, learning, in trouble and new.

## 1.0.0 (2026-11-28)

First version.

- 169 formula cards and 30 notes for SAT geometry, each card backed by real Digital SAT questions.
- Four numbered answers, shuffled every time; wrong answers drawn from the common slips.
- Some cards are asked in reverse: the formula is shown and you name it.
- A repeat interval after every answer, with a suggestion already selected.
- Today, with each topic's progress as a strip of answer bubbles.
- All formulas: search, filter, reschedule, set aside or start a card over.
- The due count in the menu bar, and a reminder notification with "Study now" and "In 1 hour".
- Open at login, as a setting.
