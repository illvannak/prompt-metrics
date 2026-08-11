# prompt-metrics

prompt-metrics reads a directory of prompt files and ranks them by length and
word-level repetition, so you can find the prompts that are bloated or looping
before they burn a context window.

```sh
go run . prompts/ --top 3
```

```
PROMPT             WORDS  CHARS  LINES  REPEAT  LONGEST
support-triage.md    412   2418     38    0.31      104
code-review.md       288   1671     27    0.18       96
summary.txt           74    431     11    0.07       58
```

## Install

```sh
git clone https://github.com/illvannak/prompt-metrics
cd prompt-metrics
go build -o pmetrics .
```

The build uses the Go standard library only; there are no modules to download.

## How it works

1. `LoadDir` collects `*.txt`, `*.md` and `*.prompt` files from the given directory.
2. `Tokenize` lowercases each file and splits it into alphanumeric words.
3. `BigramRepetition` counts adjacent word pairs and reports the share that
   appear more than once, which is a cheap signal for copy-paste loops.
4. `Analyze` combines those counts with characters, words, lines and the
   longest line length.
5. `Top` sorts the results and trims them to the requested size.

## Options

| Flag | Default | Meaning |
| --- | --- | --- |
| `--top N` | `10` | how many prompts to print |
| `--sort KEY` | `repetition` | `repetition`, `length` or `words` |
| `--json` | `false` | print a JSON array instead of a table |

The positional argument is the prompt directory and is required.

## Output format

The table has one row per prompt with the columns shown above. `REPEAT` is a
ratio between 0 and 1 and `LONGEST` is measured in runes. With `--json` the
same fields are emitted under their struct names, so the output can be piped
into `jq` or stored next to a prompt set.

```sh
go run . prompts/ --sort length --top 2 --json
```

## Development and tests

```sh
gofmt -l .
go vet ./...
go test ./...
```

Tests cover tokenizing, bigram counting, empty input, directory scanning and
ranking, and they run without network access.

## Limitations

Repetition is measured on word bigrams only; semantic duplication across
paraphrases is out of scope. Files are read fully into memory, which is fine
for prompt collections but not for multi-gigabyte logs.

## License

MIT, see `LICENSE`.
