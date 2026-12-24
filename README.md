<div align="center">

# 🎓 Masterclasses

### Self-study courses that take you from first principles to a realistic capstone

**Go · JavaScript to NestJS · Rust · Bash · DevOps · System Design · Forward Deployed Engineering**

[![Courses](https://img.shields.io/badge/courses-7%20%2B%201%20planned-blue?style=for-the-badge)](#the-courses)
[![Language](https://img.shields.io/badge/language-English-green?style=for-the-badge)](#how-to-use-this-repository)
[![License: MIT](https://img.shields.io/badge/license-MIT-yellow?style=for-the-badge)](#license)
[![Practice-first](https://img.shields.io/badge/style-practice--first-orange?style=for-the-badge)](#study-method)

[**The courses**](#the-courses) · [**Where to start**](#which-course-should-you-start-with) · [**How to use**](#how-to-use-this-repository) · [**Study method**](#study-method) · [**Contributing**](#contributing)

</div>

---

Masterclasses is a collection of written, practice-first courses by
**Assem Ali Mohammed**. Each course lives in its own folder and is built the
same way: read a chapter, do the tasks inside it, build the chapter project
from its specification, and only then compare your work with the reference
solution. Courses end in a capstone that is deliberately scoped like a large
real job, split into milestones you can show, not a toy exercise.

This is not a set of notes to skim. The courses are long, the projects build
on each other, and the solutions are separated on purpose so you have to
think before you look.


## ✨ What makes these courses different

| | |
| --- | --- |
| 🧱 **First principles** | Concepts are built from the ground up, not memorized from framework docs |
| 🛠️ **Practice-first** | Every chapter has tasks and a project you build from a specification |
| 🔒 **Solutions separated** | Reference solutions live apart, so you think before you look |
| 🏗️ **Realistic capstones** | Final projects scoped like a large real job, split into showable milestones |
| ✅ **Honest status** | Incomplete courses say so plainly, with a plan for the final shape |

## 📑 Table of contents

- [The courses](#the-courses)
- [Which course should you start with?](#which-course-should-you-start-with)
- [How to use this repository](#how-to-use-this-repository)
- [Study method](#study-method)
- [Course conventions](#course-conventions)
- [Repository structure](#repository-structure)
- [Verifying your work locally](#verifying-your-work-locally)
- [Suggested study paths](#suggested-study-paths)
- [Contributing](#contributing)
- [License](#license)

## 📚 The courses

Status is stated honestly. A course marked incomplete is not finished, and
its `COURSE_PLAN.md` describes the intended final shape.

| Course | What it covers | Size | Capstone | Status |
| --- | --- | --- | --- | --- |
| [Go](go-masterclass/) | Go from language basics to concurrency, testing, HTTP services, PostgreSQL, security, architecture, performance, and shipping | 21 chapters (00 to 20), about 240 to 300 hours | Ledgerly, a double-entry fintech service with idempotency, tenant auth, outbox, webhooks, and reconciliation (80 to 120 hours, split into milestones) | ✅ **Complete**, with exercises, projects, and solutions |
| [JavaScript to NestJS](js-ts-masterclass/) | JavaScript runtime first, then TypeScript, then HTTP and Express, then NestJS structure and dependency injection | 30 chapters (00 to 29) in four parts, about 360 hours of study plus 100 to 160 hours of projects | Ledgerly in NestJS, multi-tenant, with a pure domain core | ✅ **Complete**, and long: plan on roughly a year of steady study, not a holiday course |
| [Rust](rust-masterclass/) | Ownership and borrowing, traits, error handling, testing, concurrency, async with Tokio, HTTP services, data, security, and operations | 24 chapters (00 to 23) | Ledgerly, an enterprise-style fintech backend | 🟡 **Written, later chapters less verified**: chapters 00 to 15 have verified teaching and reference work; chapters 16 to 22 are incomplete drafts and the capstone is not implemented yet. See its `PROGRESS.md` |
| [DevOps](devops-masterclass/) | Linux, Bash, Python automation, networking, Git, Docker, CI/CD, AWS, Terraform, Kubernetes, GitOps, observability, DevSecOps, and SRE, plus a parallel Azure track | 39 chapters (00 to 38) around one FastAPI Notes API with PostgreSQL | Production-style monitored Kubernetes deployment, with milestone projects | 🟡 **Written, lighter depth** than the Go course: structured and task-driven, closer to a guided roadmap. Older overlapping chapters are kept in `devops-masterclass/archive/` |
| [Bash](bash-masterclass/) | Shell behavior, safe scripting, and operations automation | Planned 21 chapters (00 to 20), about 222 to 312 hours when finished | Sentinel (planned) | 🔴 **Incomplete snapshot**: chapters 00 and 02 are written and checked; chapter 01 has selected assets only; the rest is planned |
| [System Design](sysd-masterclass/) | Designing reliable, scalable backend systems from first principles: estimation, caching, databases, messaging, replication, consistency, consensus, and case studies | Planned 42 units (00 to 41), about 191 hours when finished | Ledgerly at Scale, a design capstone (planned) | 🟠 **Work in progress**: units 00 to 03 are present with labs and exercises; the remaining units are planned |
| [Forward Deployed Engineering (FDE)](fde-masterclass/) | Customer discovery and scoping, backend engineering in restricted environments, data integration and reconciliation, production AI evaluation, and operational handover | 36 chapters (0 to 35), about 200 to 295 hours | [Northwind Freight & Finance](fde-masterclass/capstone/northwind-engagement/README.md), a simulated eight-week customer engagement | 🟢 **Public-ready draft**: all chapters are available, with local verification coverage |
| [Low-Level Systems](Low-level-systems-masterclass/) | Systems programming close to the machine (curriculum being designed) | Planned | To be announced | ⚪ **Planned**: only the course prompt (`PROMPT.md`) exists so far |

### 👥 Who these courses are for

- Programmers who know basic programming (variables, loops, functions, and
  command-line use) and want depth, not a quick tour.
- Backend learners who want to understand the runtime and the trade-offs
  under the framework, not only the framework API.
- Self-learners who will actually build the projects. Reading without
  building will not get you the value these courses are designed for.

No prior experience in the specific language is required for the Go,
JavaScript to NestJS, or Rust courses. System Design assumes you have built
at least one small web application backed by a database.
Forward Deployed Engineering assumes basic programming, terminal and Git
use, and experience building a small web app. The core labs run offline
with Python 3 and SQLite.

## 🧭 Which course should you start with?

| If you want to... | Start with |
| --- | --- |
| Learn a backend language deeply and ship services with it | [Go](go-masterclass/) |
| Understand JavaScript properly and end at enterprise NestJS | [JavaScript to NestJS](js-ts-masterclass/) |
| Learn ownership, borrowing, and systems-level backend work | [Rust](rust-masterclass/) |
| Automate, deploy, and operate what you build | [DevOps](devops-masterclass/) |
| Get fluent and safe in the shell | [Bash](bash-masterclass/) (note the incomplete status) |
| Design systems and prepare for design interviews | [System Design](sysd-masterclass/) (note the work-in-progress status) |
| Work directly with customers to scope, ship, and hand over integrations | [Forward Deployed Engineering](fde-masterclass/) |

Pick **one** primary course at a time. The courses overlap in spirit (the
Ledgerly capstone appears in several of them, in different stacks), so
running two at once mostly duplicates effort.

## 🚀 How to use this repository

```bash
git clone https://github.com/Assem-Elmasri/Masterclasses.git
cd Masterclasses
```

Then:

1. **Pick one course folder** and open its `README.md` first. It lists the
   prerequisites, the exact tool versions the course was checked with, a
   quick start, and the full chapter roadmap with hour estimates.
2. **Set up the toolchain** for that course only. You do not need every
   language installed to use one course.
3. **Read chapters in number order.** Later chapters assume earlier ones and
   deliberately do not repeat them. For example, the NestJS chapters assume
   the Express and event-loop material instead of re-teaching it.
4. **Do the mid-chapter tasks before opening any solution.** Predict the
   output before you run code. Check your prediction against the expected
   output files.
5. **Build each chapter project yourself** using the course's project or
   lab instructions. Where starter code is provided, intentional `TODO`
   markers show where to work. Compare with the reference implementation in
   `solutions/` only after your version works, or after you are genuinely
   stuck and can name what is blocking you.
6. **Finish with the capstone, milestone by milestone.** Each milestone is a
   deliverable you could show a client or an employer, with acceptance
   criteria. Do not try to build the whole capstone in one sitting.
7. **Verify locally** with the course's own checks (see
   [Verifying your work locally](#verifying-your-work-locally)).

## 🔁 Study method

The courses reward a specific loop. Use it for every chapter:

1. **Read** the chapter and type the examples yourself. Do not copy and paste
   code you have not understood.
2. **Predict** what each example prints before running it, then run it and
   explain any difference.
3. **Do the tasks** in order. They are graded by difficulty and scoped to
   what the chapter has taught so far.
4. **Answer the self-check quiz** at the end of the chapter before revealing
   the hidden answers.
5. **Build the project** from its specification, then diff your design
   against the reference solution. Note every place your design differs and
   why.
6. **Write down what broke** and how you diagnosed it. Debugging notes are
   part of the learning, not a side effect.

A realistic pace is one chapter at a time with its project finished before
moving on. The hour estimates in each course README assume focused work;
treat them as planning numbers, not promises.

## 📐 Course conventions

Every course follows the same conventions, so once you learn the layout of
one, you know them all:

- `chapters/` holds the lessons, numbered in study order. Each chapter
  states its learning objectives, teaches the concepts, and ends with a
  recap and a self-check quiz with hidden answers.
- `projects/` holds learner project specifications and starter workspaces.
  Intentional `TODO` markers mean "your code goes here", not "unfinished
  course".
- `solutions/` holds reference implementations, task solutions, runnable
  examples, and expected-output files. It is separated on purpose: opening
  it early removes the exercise.
- `capstone/` holds the final project specification, milestones, and design
  documents such as architecture decision records, threat models, and
  runbooks where present.
- `COURSE_PLAN.md` describes the intended curriculum. `PROGRESS.md`, where
  present, records what is actually written and verified. When the two
  disagree, `PROGRESS.md` wins.
- Generated output is never committed: build folders, binaries, dependency
  folders, and local environment files are covered by `.gitignore`. Build
  everything from source using each course's instructions.
- Money in the Ledgerly capstones is modeled in integer minor units, and
  Ledgerly is an educational project. **Never use it to hold or move real
  funds.**
- Cloud chapters carry cost warnings and teardown steps. Read them before
  applying any infrastructure, set a budget alert, and know the teardown
  command first.

## 🗂️ Repository structure

```text
Masterclasses/
|-- README.md                  <- you are here
|-- .gitignore
|-- go-masterclass/            Go, complete
|   |-- chapters/              21 chapters (00 to 20)
|   |-- projects/              project specifications and starters
|   |-- solutions/             reference implementations and examples
|   |-- capstone/ledgerly/     final project and milestones
|   |-- COURSE_PLAN.md
|   |-- PROGRESS.md
|   `-- VERIFY_LOCALLY.md
|-- js-ts-masterclass/         JavaScript to NestJS, complete
|   |-- chapters/              30 chapters (00 to 29), four parts
|   |-- projects/
|   |-- solutions/
|   `-- capstone/ledgerly/
|-- rust-masterclass/          Rust, later chapters less verified
|   |-- chapters/              24 chapters (00 to 23)
|   |-- projects/
|   |-- solutions/
|   `-- capstone/
|-- devops-masterclass/        DevOps, written, lighter depth
|   |-- chapters/              39 chapters (00 to 38)
|   |-- app/                   the FastAPI Notes API used throughout
|   |-- infra/                 Terraform starters for AWS and Azure
|   |-- observability/         Prometheus configuration
|   |-- capstone/
|   |-- solutions/
|   `-- archive/               older overlapping chapters, kept for reference
|-- bash-masterclass/          Bash, incomplete snapshot
|   |-- chapters/              chapters 00 and 02 written
|   |-- projects/
|   `-- solutions/
|-- sysd-masterclass/          System Design, work in progress
|   |-- chapters/              units 00 to 03 present
|   |-- exercises/
|   |-- labs/
|   `-- capstone/
|-- Low-level-systems-masterclass/  Low-Level Systems, planned (prompt only)
`-- fde-masterclass/           Forward Deployed Engineering, public-ready draft
    |-- chapters/              36 chapters (0 to 35)
    |-- exercises/
    |-- labs/
    |-- templates/             customer deliverable templates
    |-- world/                 fictional data and local services
    `-- capstone/northwind-engagement/
```

## ✔️ Verifying your work locally

Each course ships its own checks. Run them from inside the course folder,
and read that course's README or `VERIFY_LOCALLY.md` for exact prerequisites
and for which checks need Docker or a database.

| Course | Main check |
| --- | --- |
| Go | `make check` (format, build, vet, test, race, vulnerability, link, and snippet checks) |
| JavaScript to NestJS | `npm ci` once, then `npm run verify` |
| Rust | `cargo test` per workspace, plus the scripts and exact commands in `VERIFY_LOCALLY.md` |
| DevOps | Run the app and chapter commands as written; see `INSTALL.md` for setup options, including WSL2 and Codespaces |
| Bash | `bash scripts/bootstrap-tools.sh`, then `make check` (ShellCheck, shfmt, Bats, example and snippet checks) |
| System Design | `make check` for the content currently present; `make verify` is the full-course gate and fails until the remaining units exist |
| Forward Deployed Engineering | `bash scripts/verify.sh` (use Git Bash on Windows); see the [local verification guide](fde-masterclass/VERIFY_LOCALLY.md) |

A skipped check is not a passing check. If a check needs a service you do
not have running, say so in your notes instead of assuming it would pass.

## 🛤️ Suggested study paths

These are suggestions, not requirements. Depth in one path beats shallow
coverage of all of them.

**Backend in Go**

Go masterclass end to end, then System Design units as they land, with
DevOps chapters on Docker, CI, and Kubernetes when you start shipping.

**Backend in TypeScript**

JavaScript to NestJS end to end. Do not skip the JavaScript runtime part to
reach NestJS faster; the later chapters assume it.

**Systems and backend in Rust**

Rust masterclass, reading `PROGRESS.md` first so you know which later
chapters are drafts. Pair it with Bash chapters for day-to-day shell fluency.

**DevOps and platform**

DevOps masterclass, with enough of one backend course (Go or JavaScript to
NestJS) to understand the applications you are deploying.

**Customer-facing engineering**

Forward Deployed Engineering after building a small web app. Use the
Northwind capstone to practice discovery, delivery, and handing over
operations to a customer team.

**Interview and design preparation**

System Design units that are present, plus the capstone design documents in
the Go or JavaScript to NestJS course, which show the same system designed
and built in a real stack.

## 🤝 Contributing

Contributions that keep the courses honest and runnable are welcome:

- Fix broken links, typos, and unclear explanations.
- Report code examples that do not compile or run as written, with the exact
  command and output.
- Improve a task's wording or add a missing expected-output file.
- Do not commit generated output (build folders, binaries, dependency
  folders). If your change produces it, it belongs in `.gitignore`, not in
  the commit.
- Keep solutions separated from project starters, and keep chapter numbering
  and order intact.
- Where a course has its own `CONTRIBUTING.md`, follow it for that course.

If you are unsure whether a change fits, open an issue first and describe
what you want to change and why.

## 📄 License

This repository is licensed under the [MIT License](LICENSE), and course
folders that carry their own `LICENSE` file are covered by it as well. You
are free to use, copy, modify, and share the material, including for
teaching, as long as the copyright and license notice stay with it.

---

<div align="center">

Built chapter by chapter, project by project. Pick one course, start at
chapter 00, and build everything yourself before you look at the answer.

</div>
