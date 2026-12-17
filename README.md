# Exercism Solutions

My personal solutions to [Exercism](https://exercism.org) exercises.

> [!WARNING]
> **Please don't use these solutions to pass the exercises yourself.**
> Copying a solution teaches you nothing and spoils the challenge. Exercism is only worth it if you struggle through the problems on your own. Try first, and come back here only to compare approaches once you've solved the exercise.

## Why this repo exists

- **Staying sharp**: solving exercises regularly keeps my algorithmic thinking and my knowledge of each language's syntax in shape.
- **Keeping a record**: it's a log of what I've solved and how I approached each problem.
- **Sharing my approach**: anyone curious about how I tackle problems is welcome to have a look.

All solutions are written by hand, without AI assistance.

## Structure

This repository is my [Exercism CLI](https://exercism.org/docs/using/solving-exercises/working-locally) workspace, so it follows the CLI's own layout: solutions are grouped by track (language), then by exercise. For example:

```
go/
├── hello-world/
│   ├── README.md
│   ├── go.mod
│   ├── hello_world.go
│   └── hello_world_test.go
├── leap/
│   └── ...
└── ...
```

- One folder per exercise, with the solution, the track's tests and whatever the track needs to run them (`go.mod` for Go).
- Each exercise folder keeps the problem statement downloaded from Exercism in its `README.md`, with credits to the exercise's authors.
- The generic track help (`HELP.md`), the exercise hints (`HINTS.md`) and the CLI metadata (`.exercism/`) are not committed. The exercise can be found on Exercism from its path: `<track>/<exercise>` → `https://exercism.org/tracks/<track>/exercises/<exercise>`.

### File naming

Folders and files follow what the Exercism CLI downloads:

- the track folder is the track's slug (`go`, `python`, `javascript`…);
- the exercise folder is the exercise's slug on Exercism, the part of the URL after `/exercises/`:
  `https://exercism.org/tracks/go/exercises/hello-world` → `hello-world`;
- solution and test file names are set by each track (`hello_world.go` and `hello_world_test.go` in Go) and must not be renamed, otherwise the tests and `exercism submit` won't find them.

| Exercise | Track | Difficulty | File |
|---|---|---|---|
| Hello World | Go | Easy | `go/hello-world/hello_world.go` |
| Leap | Go | Easy | `go/leap/leap.go` |

## Workflow

```sh
exercism download --track=go --exercise=hello-world   # fetch an exercise into this repo
cd go/hello-world
go test                                               # run the tests (or: exercism test)
exercism submit                                       # submit the solution
```

## Environment

- **Go**: solutions target the Go version set in each exercise's `go.mod` (currently 1.27) and use only the standard library.

### Formatting

Every Go file must be formatted with [`gofmt`](https://pkg.go.dev/cmd/gofmt) before being committed. From the repository root:

```sh
gofmt -l go    # check: lists unformatted files, must print nothing
gofmt -w go    # fix: formats every unformatted file in place
```

## Commit conventions

Commits follow [Conventional Commits](https://www.conventionalcommits.org): `type(scope): description`, in the imperative mood, lowercase, with no trailing period.

For solutions, the scope matches the track (`<track>`):

| Type | Use | Example |
|---|---|---|
| `feat` | New solution | `feat(go): solve 'Hello World'` |
| `refactor` | Improved solution, e.g. after mentoring feedback | `refactor(go): simplify 'Leap'` |
| `fix` | Corrected solution | `fix(go): handle century years in 'Leap'` |
| `docs` | README and documentation | `docs: update structure section` |
| `chore` | Maintenance, config, license | `chore: add MIT license` |

## Disclaimer

This repository is not affiliated with or endorsed by Exercism. The exercises belong to Exercism and their respective authors. Only the solutions are mine.

## License

- **My solutions** are licensed under the MIT License. See [LICENSE](LICENSE).
- **Files from Exercism** (problem statements in each exercise's `README.md`, tests, `go.mod` and starter code) are licensed under the MIT License by Exercism. See [LICENSE-EXERCISM](LICENSE-EXERCISM).
