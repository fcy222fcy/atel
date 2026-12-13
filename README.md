<h1 align="center">
  <img src="atel.svg" alt="atel" width="480">
</h1>

<p align="center"><strong>Project-local agent telemetry, stored in SQLite.</strong></p>

I've been building `atel` into my harness because I wanted to be able to go back and see everything that an agent did. There are two reasons for this:

1. I use agents for security work. I don't want my agents to hack Hugging Face. If they do, I would like to have some level of telemetry on the attack so I can be invited to Black Hat to give a talk on it. 
2. I often find myself realizing that I should probably just turn whatever action the model took into a deterministic tool. If I closed out the session, all the context was gone and I had no way of telling the model to take the exact same steps and turn the process into a tool.

`atel` records the events `Pi`, `omp`, and `Codex` report and stores them locally in `.atel/events.sqlite` for each project. You can sort of think of this as a project file for telemetry, much like `AGENTS.md` is a project file for instructions.

## Install

On macOS or Linux, install Go 1.25.8 or newer. From the root of this repository, run:

```sh
go install ./cmd/atel
atel version
```

If your shell cannot find `atel`, add `go env GOBIN`’s output to your `PATH` (if empty, use `$(go env GOPATH)/bin`).

## Record a session

From the project directory, run:

```sh
atel init
```

Then start `Pi`, `omp`, or `Codex` from that project. `Pi` must trust the project extension. In `Codex`, trust the project and use `/hooks` to review and trust the hooks. Run `atel sessions` to confirm that recording started, then inspect the output of `atel timeline --session SESSION_ID` for a native event. A configured adapter alone does not prove that it ran.

`atel init` adds `.atel/` to `.gitignore`, installs a project skill that reads `atel skill`, and configures recording for supported agents on `PATH`. Re-run it after installing another agent. Use `atel init --storage-only` to create just the database.

**Recordings stay local but can contain prompts, source code, and credentials.** `atel` does not redact secrets or delete old recordings. Review generated extensions and hooks before committing them: they contain machine-specific paths.

## Where atel fits into a harness

Normally I use `AGENTS.md` to tell the agent how I want it to work, and I build deterministic tools for the things I want it to do. I use `atel` to see how it actually uses those tools.

`Pi` and `omp` use extensions. `Codex` uses hooks or the JSONL stream from `atel run -- codex exec --json`. Either way, I can go back and see what arguments the agent passed to a tool and what it got back, without asking the model to keep a log.

![Local atel architecture: Pi, omp, Codex and custom harnesses supply events to the CLI. Review commands read the project's SQLite database and, for scoped reports, a separate scope manifest.](atel-flow.svg)

Here's how those events are organized in a project:

```text
Project
├── Session A
│   ├── Event 1   Session started
│   ├── Event 2   User prompt
│   ├── Event 3   Model usage
│   ├── Event 4   Tool started  ──┐
│   ├── Event 5   Tool finished ──┴── Action A
│   ├── Event 6   Model usage
│   ├── Event 7   Tool started  ──┐
│   └── Event 8   Tool finished ──┴── Action B
├── Session B
├── Session C
└── .atel/
    ├── events.sqlite
    └── scopes/
        └── assessment-1.json
```

`atel actions` pairs events 4 and 5 in this example so I can look at the arguments and the result together. If the agent got it wrong the first time and figured it out the second time, I can compare Action A to Action B. If I see it make the same mistake across sessions, I probably need to change how the tool works or how I've documented it in `AGENTS.md`.

Before I have another agent review the work, I run `atel scope create assessment-1`. That scope gives the agent a fixed set of sessions and a cutoff so its own review doesn't get included in the analysis.

## Review a session

Run `atel sessions` to list recent sessions. Replace `SESSION_ID` with an ID from the list.

```sh
atel summary SESSION_ID
atel timeline --session SESSION_ID
```

## Improve your harness

Here’s an example of something I’d ask an agent to do:

> Run `atel skill` to see how to use atel. Go through the last five sessions and find tools you had trouble using. Where did you get stuck? What finally worked? What should I change in my harness so you get it right the first time?

I can also ask which repeated steps are worth turning into a tool. The agent uses recorded calls to support its proposal; `atel` doesn't build or run the tool.

![A Pi agent lists sessions with `atel sessions`, inspects tool arguments and results with `atel actions` and `atel action`, and cites repeated calls in a deterministic tool proposal.](atel-deterministic-tools.svg)

### Example: Prepping atel for release and debuggin with atel

I've been using a new system I built called `Slingshot` to manage the release of software. I built it yesterday. It's not very good yet. I asked an agent to check whether atel was ready to open source. Ten minutes later, the agent was done making changes. It took another ten minutes to get those changes onto `main`.

I had an agent go back through the telemetry and the corresponding `Pi` session. Here's what it found using `atel`:

![An agent's review of the Pi session, from the release readiness request at 23:30 to confirmation that the changes were published at 23:50.](atel-slingshot-review.png)

Turns out I spent half the session troubleshooting the tool I built to save me time.

If I'd just looked at the diff, I'd have seen what the agent changed in `atel`. I'd have missed the part where I needed to fix `Slingshot`.

## Warnings

This will log sensitive information. That is quite literally its job. `Pi` will record your prompts, tool arguments, final results, and model usage by default.

Run `ATEL_PI_PROMPTS=0 pi` to omit user messages, `ATEL_PI_USAGE=0 pi` to omit model usage, or `ATEL_PI_TOOLS=0 pi` for metadata only.

In `Pi`, use `/atel off` to stop recording in the current session. This command and the `ATEL_PI_*` settings do not control `omp` or `Codex`. `omp` records native event bodies, including finalized messages and provider request/response events. `Codex` records the payloads exposed by the selected hooks or JSONL stream.

Don't commit your telemetry to git repos or I will find you and give you a firm talking to.

atel records activity through the agent's extension and hook APIs. For example, if an agent runs a Python script, atel can record the command and its output, but it won't see every file the script reads or every network request it makes.
