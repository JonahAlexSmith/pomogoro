# Pomogoro — Learn Go by Building a Pomodoro CLI

A self-guided course. You build a Pomodoro timer for the terminal, one lesson at a
time, and each lesson introduces a cluster of idiomatic Go concepts along the way.

These lessons assume you already program in *some* language. So they won't explain
what a loop or a variable is — they explain how **Go** does it, and where Go's
choices differ from what you're used to (no `while`, no exceptions, implicit
interfaces, capitalization-as-visibility, zero values, etc.).

---

## Checklist

- [x] 0 — Toolchain: go mod init, go run vs go build, the "unused imports are errors" surprise.
- [ ] 1 — Durations & constants: the type system, time.Duration, zero values, := vs var, format verbs.
- [ ] 2 — Blocking countdown: Go's single for loop, time.Ticker, your first channel receive, defer, the \r redraw trick.
- [ ] 3 — Functions & errors: multiple returns and the if err != nil idiom — why Go has no exceptions.
- [ ] 4 — Structs & methods: modeling a Pomodoro type, pointer vs value receivers, capitalization-as-visibility.
- [ ] 5 — Flags: the flag package and configurability.
- [ ] 6 — Concurrency: goroutines, channels, and select — the centerpiece. A timer that ticks and listens for keypresses is the perfect motivation, and the race detector shows up here.
- [ ] 7 — Slices & maps: session history and stats, plus the append reassignment gotcha and randomized map iteration.
- [ ] 8 — Interfaces: a small Notifier interface with swappable implementations (bell / desktop), implicit satisfaction, "accept interfaces, return structs."
- [ ] 9 — Context & signals: graceful Ctrl-C, which also fixes the goroutine leak introduced in Lesson 6.
- [ ] 10 — Persistence: JSON, struct tags, the os package.
- [ ] 11 — Packages: splitting into internal/ packages once it's big enough to warrant it.
- [ ] 12 — Testing: table-driven tests, plus the injectable-Clock pattern for testing time.

## How to use this course

Each lesson has the same shape:

- **Goal** — the feature you'll add to the app.
- **Go concepts** — what's new in the language this lesson.
- **Build it** — the task, given as signatures, hints, and stdlib pointers — *not*
  finished code. You write the code.
- **Idioms & gotchas** — Go-specific things that bite newcomers.
- **Explore** — open-ended extensions. Do as many as you like; this is where the
  learning sticks. There's no "right" answer here.
- **Checkpoint** — what you should be able to do before moving on.

Rules of the road:

1. **Type the code yourself.** Don't paste. Muscle memory matters at this stage.
2. **Run `gofmt` (or `go fmt ./...`) constantly.** Go has exactly one correct
   formatting and the tool enforces it. Stop arguing with whitespace forever.
3. **Read the error messages.** Go's compiler is strict and unusually helpful.
   Unused variables and imports are *compile errors* — embrace it.
4. **When stuck, reach for the docs:** `go doc fmt.Printf`, `go doc time.Ticker`,
   or https://pkg.go.dev. The standard library is excellent and you'll lean on it.

A good companion while you work: https://go.dev/tour and "Effective Go"
(https://go.dev/doc/effective_go).

---

## Lesson 0 — Toolchain & "hello, tomato"

**Goal:** Get a Go module compiling and running.

**Go concepts:** modules, packages, `package main` / `func main`, the toolchain.

**Build it:**

1. Initialize the module:
   ```sh
   go mod init pomogoro
   ```
   Look at the `go.mod` file it created. What's the module path? What Go version
   did it pin?
2. Create `main.go` with `package main` and a `func main()` that prints a banner
   like `🍅 pomogoro`.
3. Run it two ways and notice the difference:
   ```sh
   go run .          # compile + run, throw away the binary
   go build -o pomogoro . && ./pomogoro   # produce a real binary
   ```

**Idioms & gotchas:**

- Every Go file starts with a `package` clause. The executable entry point lives
  in `package main` with a function `main()` — no args, no return.
- Imports you don't use are a **compile error**, not a warning. Same for declared
  local variables you never read. This feels harsh; you'll grow to like it.
- There are no semicolons in your source (the lexer inserts them). This is why
  `{` must go on the *same line* as `func`/`if`/`for` — a real rule, not style.

**Explore:**

- Run `go env GOOS GOARCH`. Then cross-compile a Windows or Linux binary with
  `GOOS=linux go build .`. (Go's cross-compilation is famously painless.)
- Run `go vet .` and `gofmt -d .` on your code. What do they report?

**Checkpoint:** You can create a module, build it, run it, and you understand the
difference between `go run` and `go build`.

---

## Lesson 1 — Durations, constants & the data of a Pomodoro

**Goal:** Define the timing rules of the technique as typed values.

**Go concepts:** the type system, `const`, `iota`, `time.Duration`, `fmt`
formatting verbs, short variable declaration (`:=`) vs `var`.

Background: classic Pomodoro = 25 min work, 5 min short break, and a longer break
(15–30 min) after every 4 work intervals.

**Build it:**

1. Declare named constants for the three durations. Use the `time` package — Go
   lets you write durations *arithmetically and readably*:
   ```go
   const workDuration = 25 * time.Minute
   ```
   Note that `workDuration` here has type `time.Duration`, not `int`.
2. Write a function that, given a `time.Duration`, returns a `string` like
   `"25:00"` or `"04:59"`. Hint: `d.Minutes()`, `d / time.Minute`,
   `d % time.Minute`, and `fmt.Sprintf("%02d:%02d", ...)`.
3. Print all three durations using both `%v` and your formatter, and compare.

**Idioms & gotchas:**

- `:=` declares *and* infers type; it only works inside functions and must
  introduce at least one new variable. `var x int` is for package level or when
  you want the zero value. Don't use `var x = 5` where `x := 5` will do.
- Every type has a **zero value** (0, `""`, `false`, `nil`) — there is no
  "uninitialized". A `var d time.Duration` is a valid `0s`.
- `time.Duration` is really an `int64` count of nanoseconds with nice methods and
  a `String()`. That's why `5 * time.Minute` typechecks and prints as `5m0s`.
- Format verbs worth knowing now: `%d` (int), `%s` (string), `%v` (any, default),
  `%+v` / `%#v` (more detail — great for debugging structs later), `%q` (quoted),
  `%T` (the type itself).

**Explore:**

- Use `iota` to define an enum for session *kind*: `Work`, `ShortBreak`,
  `LongBreak`. Give the type a `String()` method later (foreshadowing Lesson 4).
- What happens if you do `25 * time.Minute` vs `time.Minute * 25` vs
  `time.Duration(25) * time.Minute`? Why does `var n = 25; n * time.Minute` fail
  to compile? (This is your first encounter with Go's no-implicit-conversion rule.)

**Checkpoint:** You can declare typed constants, format durations, and you
understand zero values and `:=` vs `var`.

---

## Lesson 2 — A blocking countdown with `for` and `time.Ticker`

**Goal:** Count one work interval down to zero, updating the terminal each second.

**Go concepts:** `for` (Go's only loop), `time.Ticker`, channels (first contact!),
`defer`, carriage-return terminal redraw.

**Build it:**

1. Write `func countdown(d time.Duration)` that prints the remaining time once per
   second until it hits zero.
2. Use a ticker:
   ```go
   ticker := time.NewTicker(time.Second)
   defer ticker.Stop()
   for remaining := d; remaining > 0; remaining -= time.Second {
       fmt.Printf("\r%s", format(remaining)) // \r returns to line start
       <-ticker.C                            // block until the next tick
   }
   ```
   Type that out and make sure you understand each line before moving on.
3. Call it from `main` with a short duration (e.g. `5 * time.Second`) while
   testing — you don't want to wait 25 minutes to see a bug.

**Idioms & gotchas:**

- Go has **one loop keyword**: `for`. It covers C-style, while-style
  (`for cond {}`), and infinite (`for {}`). There is no `while`.
- `<-ticker.C` is a **channel receive**. It blocks until a value is available.
  `ticker.C` is a `chan time.Time`. This is your gateway drug to concurrency.
- `defer` schedules a call to run when the surrounding function returns — perfect
  for cleanup (`ticker.Stop()`, file `Close()`, unlock). Deferred calls run
  last-in-first-out.
- `\r` (carriage return) moves the cursor to column 0 without a newline, so each
  print overwrites the previous — that's your live countdown. (`\n` would scroll.)

**Explore:**

- Render a progress bar: `[#####-----] 50%`. Compute the ratio from
  `elapsed / total`. (You'll need `strings.Repeat`.)
- The `\r` trick leaves trailing characters when the new line is shorter than the
  old. How would you clear the line? (Hint: pad with spaces, or look up the ANSI
  escape `\033[K`.)
- Ticker drift: `time.Sleep(time.Second)` in a loop accumulates error; a ticker
  doesn't. Why? Skim `go doc time.Ticker` and `go doc time.Sleep`.

**Checkpoint:** You can write Go loops, receive from a channel, use `defer`, and
draw an updating line in the terminal.

---

## Lesson 3 — Functions, multiple returns & errors

**Goal:** Build a `runSession` function and start handling failure the Go way.

**Go concepts:** multiple return values, the `error` type, the `if err != nil`
idiom, named returns, no exceptions.

**Build it:**

1. Write `func runSession(kind SessionKind, d time.Duration) error` that prints
   what's starting, runs the countdown, then prints completion. For now it can
   only fail in contrived ways — that's fine, you're learning the *shape*.
2. Write a tiny parser to convert user text to a duration, returning an error on
   bad input:
   ```go
   func parseMinutes(s string) (time.Duration, error)
   ```
   Use `strconv.Atoi`, and construct an error with `fmt.Errorf("…%q…", s)` or
   `errors.New`. Validate: reject zero/negative.
3. Call it and handle both outcomes:
   ```go
   d, err := parseMinutes(input)
   if err != nil {
       fmt.Println("invalid:", err)
       return
   }
   ```

**Idioms & gotchas:**

- **Errors are values, not exceptions.** Functions that can fail return
  `(result, error)` and you check `err` immediately. There is no try/catch. This
  is the single biggest day-to-day difference from most languages.
- The last return value being `error` is a near-universal convention. `nil` error
  means success.
- `panic`/`recover` exist but are for *truly* exceptional, unrecoverable
  situations (programmer bugs), **not** ordinary control flow. Don't reach for
  them to emulate exceptions.
- Wrap errors with context as they bubble up: `fmt.Errorf("parse minutes: %w", err)`.
  The `%w` verb preserves the original for `errors.Is` / `errors.As` (Lesson 8).

**Explore:**

- Accept friendlier input: `"25m"`, `"90s"`, `"1h"`. There's a stdlib function
  that already does this — find it. (Hint: `go doc time.ParseDuration`.) When
  would you use the stdlib parser vs your own?
- Make `parseMinutes` return a custom error type instead of a string error. (You
  only need a struct with an `Error() string` method — that's the whole
  `error` interface.)

**Checkpoint:** You're comfortable returning and checking errors, and you know why
Go has no exceptions.

---

## Lesson 4 — Structs & methods: model the timer

**Goal:** Replace loose variables and functions with a `Pomodoro` type.

**Go concepts:** `struct`, methods, value vs pointer receivers, constructors by
convention (`New…`), encapsulation via capitalization.

**Build it:**

1. Define a struct that holds the configuration and running state, e.g.:
   ```go
   type Pomodoro struct {
       WorkDur       time.Duration
       ShortBreakDur time.Duration
       LongBreakDur  time.Duration
       LongEvery     int // long break after this many work intervals
       completed     int // unexported: internal counter
   }
   ```
2. Add a constructor `func New() *Pomodoro` returning sensible defaults.
3. Convert your functions into **methods**:
   ```go
   func (p *Pomodoro) RunWork() error
   func (p *Pomodoro) nextBreakKind() SessionKind
   ```
4. Add a method that runs one full cycle: work → the appropriate break →
   increment `completed`.

**Idioms & gotchas:**

- Capitalization *is* the access modifier. `WorkDur` is exported (visible to other
  packages); `completed` is package-private. There is no `public`/`private`
  keyword.
- **Pointer receiver `(p *Pomodoro)` vs value `(p Pomodoro)`:** use a pointer when
  the method mutates the struct or the struct is large. Mutating through a value
  receiver changes a *copy* and is a classic beginner bug. Pick one receiver style
  per type and be consistent.
- Go has no constructors built into the language. The convention is a function
  named `New` or `NewThing` that returns the (often pointer) value.
- No classes, no inheritance. Composition via **embedding** is the Go way (see
  Explore).

**Explore:**

- Add a `String()` method to your `SessionKind` enum so it prints `"Work"` /
  `"Short Break"`. Implementing `String() string` makes any type satisfy
  `fmt.Stringer`, and `%v`/`Println` will use it automatically — your first taste
  of interfaces working *implicitly*.
- Try **embedding**: give `Pomodoro` an embedded `Stats` struct and call its
  methods directly on the `Pomodoro`. How does method promotion work?
- Demonstrate the value-vs-pointer bug to yourself: write a mutating method with a
  value receiver and watch the change vanish.

**Checkpoint:** You can model data with structs, attach methods, and choose
receiver types deliberately.

---

## Lesson 5 — Configuration via flags

**Goal:** Let the user set durations and counts from the command line.

**Go concepts:** the `flag` package, `os.Args`, pointers from flag definitions.

**Build it:**

1. Use the `flag` package to accept options, e.g.:
   ```
   pomogoro -work 25m -short 5m -long 15m -rounds 4
   ```
   `flag.Duration` exists and is perfect here:
   ```go
   work := flag.Duration("work", 25*time.Minute, "length of a work interval")
   rounds := flag.Int("rounds", 4, "work intervals before a long break")
   flag.Parse()
   ```
   Note `work` is a `*time.Duration` — flags hand you pointers. Dereference with
   `*work`.
2. Feed those into your `New()` / `Pomodoro`.
3. Run `pomogoro -h` and admire the auto-generated usage text.

**Idioms & gotchas:**

- `flag.Parse()` must be called once, after all flags are defined, before you read
  their values.
- `flag.Args()` returns the leftover positional arguments (non-flag args) — useful
  if you later add subcommands like `pomogoro start` / `pomogoro stats`.
- `os.Args[0]` is the program name; `os.Args[1:]` are the raw arguments if you ever
  want to parse them yourself.

**Explore:**

- Add a `-no-color` or `-quiet` boolean flag (`flag.Bool`) and respect it.
- Subcommands: look at `flag.NewFlagSet` to build `pomogoro start …` and
  `pomogoro stats` with independent flag sets. (Many real CLIs use the `cobra`
  library for this — but do it with the stdlib first to understand what `cobra`
  buys you.)
- What's the precedence story if you want flags *and* environment variables *and*
  a config file? Sketch the order; you don't have to build it all.

**Checkpoint:** Your app is configurable from the command line and prints helpful
usage.

---

## Lesson 6 — Concurrency: goroutines, channels & `select`

This is the heart of Go, and a Pomodoro timer is the ideal excuse for it. Right
now your countdown *blocks* — you can't do anything while it runs. We'll fix that.

**Goal:** Tick the timer **and** listen for the user pressing keys (pause, skip,
quit) at the same time.

**Go concepts:** goroutines (`go f()`), channels (`make`, send `ch <-`, receive
`<-ch`), `select`, the producer/consumer pattern, closing channels.

**Build it:**

1. Spawn a goroutine that reads lines from stdin and sends commands on a channel:
   ```go
   commands := make(chan string)
   go func() {
       sc := bufio.NewScanner(os.Stdin)
       for sc.Scan() {
           commands <- strings.TrimSpace(sc.Text())
       }
   }()
   ```
   This runs *concurrently* with your timer.
2. Rewrite the countdown loop around a `select` that waits on whichever happens
   first — the next tick or a user command:
   ```go
   for remaining > 0 {
       select {
       case <-ticker.C:
           remaining -= time.Second
           redraw(remaining)
       case cmd := <-commands:
           switch cmd {
           case "p": // pause/resume
           case "s": // skip
           case "q": // quit
           }
       }
   }
   ```
3. Implement pause (stop decrementing but keep the program alive), skip (break out
   early), and quit.

**Idioms & gotchas:**

- A **goroutine** is a function call prefixed with `go`. It's not a thread — the
  runtime multiplexes thousands onto a few OS threads. Cheap to create.
- **Channels** are typed pipes for communicating *between* goroutines. The Go
  motto: *"Don't communicate by sharing memory; share memory by communicating."*
- **`select`** blocks until one of its cases can proceed; if several are ready it
  picks one at random. This is how you wait on multiple channels — the timer tick
  and the keyboard — without busy-looping.
- An unbuffered channel send blocks until a receiver is ready (a rendezvous). This
  is a feature: it synchronizes the two goroutines.
- **Goroutine leaks** are the new memory leak. If `main` returns, all goroutines
  die abruptly. Think about who stops the stdin goroutine. (This sets up Lesson 9.)
- `bufio.Scanner` reads *lines* (you press Enter). True single-keypress input
  needs raw terminal mode — see Explore.

**Explore:**

- **Single-key controls** (no Enter): put the terminal into raw mode with
  `golang.org/x/term` (`term.MakeRaw`) and read one byte at a time. Remember to
  restore the terminal on exit (`defer`!). This is fiddly but very satisfying.
- Add a buffered channel (`make(chan string, 8)`) somewhere and observe how send
  behavior changes. When is buffering the right call?
- Run your program with `go run -race .`. The **race detector** is one of Go's
  best tools — deliberately introduce a shared variable touched by two goroutines
  without a channel/lock and watch it catch you.

**Checkpoint:** You understand goroutines, channels, and `select`, and your timer
responds to input while counting down. This is the concept that makes Go *Go*.

---

## Lesson 7 — Loops, slices & maps: tracking sessions

**Goal:** Drive a full sequence of intervals and record what happened.

**Go concepts:** slices (append, len, cap, slicing), maps, `range`, the
work-loop pattern.

**Build it:**

1. Define a record type and keep a history:
   ```go
   type Record struct {
       Kind      SessionKind
       Started   time.Time
       Duration  time.Duration
       Completed bool // false if skipped/quit
   }
   var history []Record
   ```
   Append after each session: `history = append(history, r)`.
2. Run the main loop: alternate work and breaks indefinitely (or until quit),
   inserting a long break after every `LongEvery` work intervals.
3. Compute and print stats at the end: total work time, completed count. Use a
   `map[SessionKind]int` to tally by kind, and `range` to iterate.

**Idioms & gotchas:**

- A **slice** is a view (pointer + len + cap) over a backing array. `append` may
  reallocate; always assign the result back: `s = append(s, x)`. Forgetting the
  reassignment is a classic bug.
- `range` over a slice yields `(index, value)`; over a map yields `(key, value)`.
  Use `_` to discard the one you don't want: `for _, r := range history {`.
- **Map iteration order is randomized** on purpose — never rely on it. If you need
  ordered output, collect keys into a slice and `sort` them.
- Reading a missing map key returns the value's zero value (no panic). The
  comma-ok form tells you if it was present: `v, ok := m[k]`.
- The zero value of a slice/map is `nil`. You can `range` and `append` to a nil
  slice, but you must `make` a map before writing to it.

**Explore:**

- Compute a "current streak" of consecutive completed work intervals.
- Group records by calendar day (`time.Time.Truncate` / `.Format("2006-01-02")` —
  yes, Go's reference time is `Mon Jan 2 15:04:05 2006`; learn why it's that exact
  date).
- Pre-size a slice you know the length of with `make([]Record, 0, n)`. Measure
  whether it matters. (It usually doesn't until it does.)

**Checkpoint:** You can use slices, maps, and `range` fluently, and your app
reports session stats.

---

## Lesson 8 — Interfaces: pluggable notifications

**Goal:** Notify the user when an interval ends — terminal bell now, desktop
notification later — without your timer code caring which.

**Go concepts:** interfaces, implicit satisfaction, accepting interfaces /
returning structs, `errors.Is` / `errors.As`, nil-interface gotcha.

**Build it:**

1. Define the smallest useful interface:
   ```go
   type Notifier interface {
       Notify(title, message string) error
   }
   ```
2. Implement it two ways:
   - `BellNotifier` — prints `"\a"` (the terminal bell) and a line of text.
   - `LogNotifier` — just prints, for `-quiet` mode.
   Neither type needs to *declare* that it implements `Notifier`. If it has the
   method, it satisfies the interface. That's **implicit satisfaction** — a
   defining feature of Go.
3. Have `Pomodoro` hold a `Notifier` field and call it at each transition. Pick the
   concrete implementation in `main` based on flags.

**Idioms & gotchas:**

- "**Accept interfaces, return concrete types.**" Functions take the narrow
  interface they need; constructors return the concrete struct.
- Keep interfaces **small** — one or two methods. Go interfaces are discovered,
  not designed up front; you extract them when two implementations appear.
- The **nil-interface trap**: an interface holding a nil pointer is *not* `== nil`.
  This trips up everyone once. Read about it so it only happens to you once.
- Now revisit error handling: `errors.Is(err, target)` checks the chain (built via
  `%w`); `errors.As(err, &typedErr)` extracts a specific error type. This is why
  wrapping matters.

**Explore:**

- Real desktop notifications: shell out via `os/exec` to `osascript` on macOS
  (`display notification`) or `notify-send` on Linux. Wrap that in a
  `DesktopNotifier` that satisfies the same interface — your timer code doesn't
  change at all. That's the payoff of programming to an interface.
- Compose notifiers: a `MultiNotifier []Notifier` whose `Notify` calls each in
  turn and joins their errors (`errors.Join`). It's a `Notifier` that contains
  `Notifier`s.
- Add a sound: play a file with `afplay` (macOS) / `paplay` (Linux) behind a flag.

**Checkpoint:** You can define and implement interfaces, you understand implicit
satisfaction and the "small interfaces" philosophy, and you can swap behavior
without touching call sites.

---

## Lesson 9 — Graceful shutdown: `context` & signals

**Goal:** Handle Ctrl-C cleanly — stop the timer, restore the terminal, save
state, exit without orphaned goroutines.

**Go concepts:** `context.Context`, cancellation propagation, `os/signal`,
`signal.NotifyContext`, the `<-ctx.Done()` pattern.

**Build it:**

1. Create a context that's canceled on interrupt:
   ```go
   ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
   defer stop()
   ```
2. Thread `ctx` into your run methods: `func (p *Pomodoro) Run(ctx context.Context) error`.
3. Add `case <-ctx.Done():` to your `select`. On cancellation: stop tickers, run
   your `defer`s (terminal restore from Lesson 6's raw mode, save from Lesson 10),
   and return.

**Idioms & gotchas:**

- **`context.Context` is the standard way to carry cancellation/deadlines** across
  API boundaries. By convention it's the *first* parameter, named `ctx`.
- `ctx.Done()` returns a channel that's closed when the context is canceled —
  receiving from a closed channel returns immediately, which is exactly what you
  want in a `select`.
- This is how you fix the goroutine leak from Lesson 6: the stdin goroutine and the
  timer both watch `ctx.Done()` and exit when it fires.
- Don't store a `Context` in a struct; pass it explicitly. (One of the few hard
  rules in the `context` docs.)

**Explore:**

- Add a per-session deadline with `context.WithTimeout` and let the timer be
  *driven* by the context expiring rather than your own countdown math. Two valid
  designs — which do you prefer and why?
- Catch `SIGTERM` too, not just `os.Interrupt`. What's the difference?
- Print a friendly summary on exit ("3 pomodoros completed, nice work") — but only
  on clean shutdown.

**Checkpoint:** Your app shuts down gracefully and you understand context-based
cancellation — the backbone of real Go services.

---

## Lesson 10 — Persistence: JSON, files & the `os` package

**Goal:** Save session history to disk and load it on startup.

**Go concepts:** `encoding/json`, struct tags, `os.ReadFile` / `os.WriteFile`,
file paths, `os.UserConfigDir`, marshaling.

**Build it:**

1. Add JSON tags to your `Record` struct:
   ```go
   type Record struct {
       Kind     SessionKind `json:"kind"`
       Started  time.Time   `json:"started"`
       Duration Duration    `json:"duration"` // see gotcha below
   }
   ```
2. Decide on a file location: `os.UserConfigDir()` + `"/pomogoro/history.json"`.
   Create the directory with `os.MkdirAll`.
3. Write `save([]Record) error` and `load() ([]Record, error)` using
   `json.MarshalIndent` / `json.Unmarshal` and `os.WriteFile` / `os.ReadFile`.
4. Load history at startup (treat "file not found" as "empty history", not an
   error) and save after each session and on shutdown.

**Idioms & gotchas:**

- Only **exported (capitalized) fields** are marshaled. A lowercase field is
  silently skipped — a frequent "why is my JSON empty?" moment.
- Struct tags (`json:"..."`) control the wire names. `,omitempty` skips zero
  values; `-` excludes a field.
- `time.Duration` marshals as a raw nanosecond integer (ugly: `1500000000000`).
  Decide if you care — a common fix is a wrapper type with custom
  `MarshalJSON`/`UnmarshalJSON`. Good interface practice.
- Handle "not exist" deliberately: `errors.Is(err, os.ErrNotExist)` (ties back to
  Lesson 8).
- `os.WriteFile` truncates and rewrites the whole file. For crash-safety you'd
  write to a temp file and `os.Rename` — atomic on most systems. (Explore.)

**Explore:**

- Add a `pomogoro stats` subcommand (from Lesson 5) that loads history and prints a
  weekly summary — pomodoros per day, total focus time.
- Append-only log instead of rewrite: one JSON object per line (JSONL) via
  `json.Encoder`. Pros/cons vs a single array?
- Make the storage swappable behind a `Store` interface (`Load`/`Save`) with a
  JSON implementation now and room for SQLite later. Notice this is the Lesson 8
  pattern again.

**Checkpoint:** Your app persists data across runs and you can (de)serialize JSON
idiomatically.

---

## Lesson 11 — Packages & project layout

**Goal:** Split the growing `main.go` into well-organized packages.

**Go concepts:** multi-package layout, exported vs unexported across package
boundaries, import paths, `internal/`, package-level docs.

**Build it:**

1. Refactor into something like:
   ```
   pomogoro/
     main.go              # package main: flag parsing, wiring, calls into below
     internal/
       timer/             # the Pomodoro type, countdown, select loop
       notify/            # Notifier interface + implementations
       store/             # load/save history
   ```
2. Move types accordingly. The compiler will force you to *export* (capitalize)
   what crosses package lines and keep the rest private — a great lesson in API
   surface.
3. Import with the full module path: `import "pomogoro/internal/timer"`.

**Idioms & gotchas:**

- Package name = the identifier you type at call sites (`timer.New`), and by
  convention matches the directory. Keep names short, lowercase, no underscores.
- **`internal/`** is special: packages under it can only be imported by code rooted
  at the parent. Use it to keep your API private while you experiment.
- Avoid a package literally named `util`/`common` — name by *what it provides*, not
  vaguely. Go pushes you toward cohesive packages.
- Watch for **import cycles** — Go forbids them outright. They usually signal a
  type living in the wrong package.

**Explore:**

- Add a package-level doc comment (a `// Package timer …` comment above the
  `package` clause) and view it with `go doc ./internal/timer`.
- Is your layout fighting you? Read https://go.dev/doc/modules/layout — note that
  small projects often *don't* need `cmd/` and `pkg/`. Resist over-structuring.

**Checkpoint:** Your code is organized into packages and you understand Go's
visibility and import rules across them.

---

## Lesson 12 — Testing

**Goal:** Write tests for the pure logic (parsing, formatting, stats, transitions).

**Go concepts:** the `testing` package, table-driven tests, `t.Run` subtests,
`go test`, coverage, testable design.

**Build it:**

1. For `format(d time.Duration) string`, create `format_test.go` in the same
   package:
   ```go
   func TestFormat(t *testing.T) {
       cases := []struct {
           name string
           in   time.Duration
           want string
       }{
           {"zero", 0, "00:00"},
           {"under a minute", 59 * time.Second, "00:59"},
           {"work", 25 * time.Minute, "25:00"},
       }
       for _, c := range cases {
           t.Run(c.name, func(t *testing.T) {
               if got := format(c.in); got != c.want {
                   t.Errorf("format(%v) = %q, want %q", c.in, got, c.want)
               }
           })
       }
   }
   ```
2. Test `parseMinutes` for both success and error paths.
3. Test the long-break logic: after `LongEvery` work intervals, the next break is a
   long one.
4. Run `go test ./...`, then `go test -cover ./...`.

**Idioms & gotchas:**

- Test files end in `_test.go`; test functions are `func TestXxx(t *testing.T)`.
  No assertion library needed (and the community largely avoids them) — you `if`
  and call `t.Errorf` / `t.Fatalf`.
- **Table-driven tests** are *the* Go testing idiom. Lean into them.
- `t.Errorf` reports and continues; `t.Fatalf` stops that test. Always include
  *got vs want* in the message — future-you will thank you.
- Testability is a design pressure: pure functions and injected interfaces (your
  `Notifier`, `Store`) are trivial to test; code that reaches straight for the
  clock or the network isn't. Notice how earlier lessons set this up.

**Explore:**

- The clock problem: how do you test time-based logic without waiting? Introduce a
  `Clock` interface (`Now() time.Time`, `Tick(d) <-chan time.Time`) and inject a
  fake in tests. This is a hugely transferable Go pattern.
- Write an `Example` function (`func ExampleFormat()`) with an `// Output:` comment
  — it's run as a test *and* shows up in your docs.
- Add a `Makefile` or just memorize: `go test ./...`, `go vet ./...`,
  `go build ./...`. Wire them into a pre-commit habit.

**Checkpoint:** You can write idiomatic Go tests and you understand how design
choices make code testable.

---

## Capstone & where to go next

By now you have a real, concurrent, configurable, tested Pomodoro CLI. Pick a
direction to deepen:

- **Polish the TUI** with `github.com/charmbracelet/bubbletea` — a delightful Go
  TUI framework built on exactly the goroutine/channel/`select` model you learned.
- **Distribute it:** `go install pomogoro@latest`, or build release binaries for
  multiple platforms (revisit `GOOS`/`GOARCH` from Lesson 0). Look at `goreleaser`.
- **Generics** (Go 1.18+): refactor a helper or your `MultiNotifier` to use type
  parameters. You deliberately didn't need them earlier — that's the point; reach
  for generics only when duplication demands it.
- **Benchmark** something with `go test -bench .` and read a CPU profile via
  `pprof`.

### Go idiom cheat-sheet (keep handy)

- Format on save (`gofmt`). Run `go vet` and `staticcheck`. Non-negotiable.
- Handle every error explicitly: `if err != nil { return fmt.Errorf("…: %w", err) }`.
- Capitalization = visibility. Lowercase = package-private.
- Zero values are usable; design types so the zero value is meaningful.
- Accept interfaces, return concrete types; keep interfaces small.
- `defer` for cleanup, right after acquiring the resource.
- Don't share memory by communicating — communicate by sharing (use channels).
- Pass `context.Context` first; don't store it in structs.
- Prefer composition (embedding) over inheritance — Go has no inheritance anyway.
- When in doubt: `go doc <thing>`, the Tour, and Effective Go.

Happy focusing — and happy Go-ing. 🍅
