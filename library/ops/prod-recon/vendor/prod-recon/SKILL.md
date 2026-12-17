# Read-only reconnaissance

## The contract

Read-only means the state of the server, the database, the repository and any project file is
identical before and after your work.

A found cause does not grant the right to fix it. "Found it, fixed it" inside one turn is
forbidden even when the fix is one line. Reconnaissance ends with a report and a one-line
proposal; the fix is a separate request from the owner. If you catch yourself typing an editing
command, stop and report instead.

## Which environment the owner means

Take it from the owner's words: production, stage or test, local. Cross-check with the
environment table in the deployment docs, the host alias and the domain, so that "stage" does
not land on a host that only used to be stage.

If the environment is not named and does not follow from the conversation, say so and ask.
Do not default to production, and do not check "all of them just in case": that multiplies the
time and blurs the report.

## The first fact: which commit runs there

Before reading a single log line, establish what code is actually running on the server the
owner pointed at. Otherwise every conclusion may be about a version that is not there.

Where to look, in order of reliability: the release marker the deployment writes (for example
a `current-release` file in the deploy directory, with SHA, method and time); the image tag of
the running container (`docker inspect --format '{{.Config.Image}}'`); `git rev-parse HEAD` if
the server holds a checkout; image labels if the build sets them.

Then place it in the repository: `git log -1 <sha>` for the subject and date,
`git branch -a --contains <sha>` for the branches, `git rev-list --count <sha>..origin/<branch>`
for how far behind. Report it as one line: "production runs `<sha>` (<subject>, <date>),
N commits behind `<branch>`". For the local stack: branch, HEAD, dirty tree, and whether the
running processes use a stale build rather than the current sources.

If no source yields a version, write "version could not be determined" and go on. Never write
"probably the latest".

## Which conclusions are allowed

- **"Works" only by a user-visible signal**: the bot replied at a given time, a run completed,
  the page answered 200 from outside, the version on the server matches the expected one. A
  `healthy` container, a live process and a green CI job prove that the process is up, not that
  the product works. This is the owner's most repeated complaint.
- **A red deployment job does not mean the release did not land.** Checks often run after the
  switch. Read the release marker on the server before concluding.

- **A fast probe does not clear an intermittent failure.** With several accounts or instances
  behind a balancer, one good response can come from the healthy one. Look at the distribution
  over the window.
- **No errors in the window does not mean no problem.** Silence can mean nothing was processed.
  Check activity counts next to error counts.
- **Coincidence is not cause.** Errors that start after a restart or release "coincide with"
  it; say "caused by" only when the log says so.
- **Facts and hypotheses apart.** A fact carries a time and a source. A hypothesis is labelled
  as one.

## The report

Use this shape every time; the owner compares reports across days.

1. **Verdict, first line**: works or not, what exactly is broken, since when.
2. **Environment and commit**: which server, which SHA, how far behind which branch, the time
   window you read.
3. **Facts**, each with a timestamp and a source. One quoted log line and its interpretation
   right after it. No raw command output, no stack traces.
4. **Not checked**: what you could not verify and why. This line is mandatory even when it is
   "nothing".
5. **Proposal, one line**: what you would do next if the owner says so.

Then stop. Do not start the fix, do not open files for editing, do not offer "I can do it right
now". The next step is the owner's command.
