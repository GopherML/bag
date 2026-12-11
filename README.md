# Bag &emsp; [![GoDoc][GoDoc Badge]][GoDoc URL] [![Coverage][Coverage Badge]][Coverage URL] [![CI][CI Badge]][CI URL] [![Contributors][Contributors Badge]][Contributors URL] [![Go Version][Go Version Badge]][Go Version URL] [![MIT licensed][License Badge]][License URL]

[GoDoc Badge]: https://pkg.go.dev/badge/github.com/GopherML/bag
[GoDoc URL]: https://pkg.go.dev/github.com/GopherML/bag
[Coverage Badge]: https://codecov.io/gh/GopherML/bag/branch/main/graph/badge.svg
[Coverage URL]: https://codecov.io/gh/GopherML/bag
[CI Badge]: https://github.com/GopherML/bag/actions/workflows/ci.yml/badge.svg
[CI URL]: https://github.com/GopherML/bag/actions/workflows/ci.yml
[Contributors Badge]: https://img.shields.io/badge/all_contributors-4-orange.svg
[Contributors URL]: #contributors-
[Go Version Badge]: https://img.shields.io/badge/Go-1.27.3+-00ADD8?logo=go&logoColor=white
[Go Version URL]: go.mod
[License Badge]: https://img.shields.io/badge/license-MIT-blue.svg
[License URL]: LICENSE

![Bag billboard](billboard.webp)

GopherML's pure-Go Bag-of-Words (`BoW`) and Naive Bayes text classification library and CLI, built around declarative "BoW-as-code" training sets.

## Highlights

- **Pure-Go Naive Bayes BoW classifier**: Fast, zero-CGo text classification using word or character n-gram frequency vocabularies and configurable Laplace smoothing.
- **Word & character n-grams with inbound normalization**: Switch cleanly between word-level and character-level n-grams (`unigram`, `bigram`, `trigram`, or custom widths) with built-in inbound text normalization.
- **Declarative "BoW-as-code" YAML training sets**: Version-control model configuration and labeled training samples together in human-readable YAML files loaded directly via `bag.NewFromTrainingSetFile` or `bag-cli`.
- **Dual library & CLI workflow**: Embed `github.com/GopherML/bag` directly in Go services or pipe `stdin` into `bag-cli` so shell scripts and non-Go applications can consume the same training sets.

**Scope & execution boundaries:** `bag` is an in-memory Naive Bayes n-gram frequency classifier and CLI—not a neural word-embedding runtime, transformer model, or networked inference daemon (for neural/LLM workloads, see `GopherML/neuralnetwork` and `GopherML/llama`). Because Bag-of-Words models score unordered n-gram occurrences within the configured `NGramSize` window, long-range syntax outside that window is intentionally ignored. Memory-mapped (`MMAP`) binary model persistence is tracked as a future goal; models currently initialize in memory from Go structs, incremental `Train` calls, or YAML training-set files.

![Bag live classification demo](demo/demo.gif)

## Install

Requires **Go 1.27.3+** ([go.mod](go.mod)).

```sh
# Add the Go library to your module
go get [github.com/GopherML/bag](https://github.com/GopherML/bag)

# Install the standalone CLI binary
go install [github.com/GopherML/bag/bag-cli@latest](https://github.com/GopherML/bag/bag-cli@latest)
```

## Quickstart

```go
package main

import (
	"fmt"
	"log"

	"[github.com/GopherML/bag](https://github.com/GopherML/bag)"
)

func main() {
	// Zero-value Config uses defaults:
	// NGramSize: 3 (trigram), NGramType: "word", SmoothingParameter: 1.0
	classifier, err := bag.New(bag.Config{
		NGramSize: 1,
		NGramType: "word",
	})
	if err != nil {
		log.Fatal(err)
	}

	classifier.Train("I love this product, it is amazing!", "positive")
	classifier.Train("I am very happy with this.", "positive")
	classifier.Train("Very good", "positive")

	classifier.Train("This is the worst thing ever.", "negative")
	classifier.Train("I hate this so much.", "negative")
	classifier.Train("Not good", "negative")

	results := classifier.GetResults("I am very happy with this product.")
	fmt.Println("scores by label:", results)
	fmt.Println("best match:", results.GetHighestProbability())
}
```

## API & Configuration Map

### Core Types & Constructors

| Symbol | Signature / Underlying Type | Role & Contract |
| :--- | :--- | :--- |
| `bag.New` | `func New(c Config) (*Bag, error)` | Validates `Config` (applying defaults for zero fields) and initializes an empty `*Bag` ready for `Train` calls |
| `bag.NewFromTrainingSet` | `func NewFromTrainingSet(t TrainingSet) (*Bag, error)` | Initializes and pre-trains a `*Bag` from an in-memory `TrainingSet` (`Config` + `SamplesByLabel`) |
| `bag.NewFromTrainingSetFile` | `func NewFromTrainingSetFile(filepath string) (*Bag, error)` | Parses a YAML training-set file from disk and returns a pre-trained `*Bag` |
| `(*Bag).Train` | `func (b *Bag) Train(in, label string)` | Normalizes `in`, extracts configured n-grams, and records sample counts under `label` |
| `(*Bag).GetResults` | `func (b *Bag) GetResults(in string) Results` | Scores `in` against all trained labels and returns per-label probabilities |
| `Results` | `map[string]float64` | Probability map keyed by classification label; call `results.GetHighestProbability()` for the top label |
| `SamplesByLabel` | `map[string]Samples` (`Samples` is `[]string`) | Training samples grouped by target label |
| `Vocabulary` | N-gram encounter counter | Tracks frequency counts per extracted n-gram token |

### Configuration & Defaults (`bag.Config`)

Calling `c.Validate()` (invoked automatically by constructors) populates omitted or zero-valued fields with the package defaults:

| Go Field | YAML Key | Type | Default Constant | Behavior |
| :--- | :--- | :--- | :--- | :--- |
| `NGramSize` | `ngram-size` | `int` | `DefaultNGramSize = 3` | Token window width (`1` = unigram, `2` = bigram, `3` = trigram, etc.) |
| `NGramType` | `ngram-type` | `string` | `DefaultNGramType = "word"` | Tokenization granularity: `"word"` or `"character"` |
| `SmoothingParameter` | `smoothing-parameter` | `float64` | `DefaultSmoothingParameter = 1` | Laplace smoothing constant applied to unseen n-grams |

## Core Workflows

### 1. Pre-Training from In-Memory `TrainingSet`

When labeled samples are already loaded in memory (for example from a database or JSON payload), construct and train in one step with `bag.NewFromTrainingSet`:

```go
ts := bag.TrainingSet{
	Config: bag.Config{
		NGramSize:          2,
		NGramType:          "word",
		SmoothingParameter: 1,
	},
	Samples: bag.SamplesByLabel{
		"positive": {
			"I love this product, it is amazing!",
			"I am very happy with this.",
			"Very good",
		},
		"negative": {
			"This is the worst thing ever.",
			"I hate this so much.",
			"Not good",
		},
	},
}

classifier, err := bag.NewFromTrainingSet(ts)
if err != nil {
	return err
}

match := classifier.GetResults("I am very happy with this product.").GetHighestProbability()
```

### 2. Declarative "BoW-as-Code" YAML Files

Store `config` and `samples` together in a YAML training set so classification rules can be reviewed in pull requests and shared across languages (see [`examples/`](examples) for complete datasets):

```yaml
config:
  ngram-size: 1
  ngram-type: word
  smoothing-parameter: 1
samples:
  yes:
    - "yes"
    - "Yeah"
    - "Yep"
  no:
    - "No"
    - "Nope"
    - "Nah"
```

Load the file directly in Go:

```go
classifier, err := bag.NewFromTrainingSetFile("intent.yaml")
if err != nil {
	return err
}

results := classifier.GetResults("Yep")
best := results.GetHighestProbability()
```

### 3. Command-Line Interface (`bag-cli`)

`bag-cli` evaluates `stdin` lines against a YAML training set in either single-shot pipe mode (default, suppressing setup banners and exiting immediately after the first classification result) or continuous interactive REPL mode (shown in the demo at the top of this README):

| Flag | Type | Default | Description |
| :--- | :--- | :--- | :--- |
| `-training` | `string` | `""` *(required)* | Path to the YAML training-set file (`./path/to/training.yaml`) |
| `-interactive` | `bool` | `false` | Keep reading newline-delimited inputs until interrupted (`false` classifies one line from `stdin` and exits) |

```sh
# Single-shot classification from a shell pipe (exits after first result)
echo "Yep" | bag-cli -training ./intent.yaml

# Interactive multi-line REPL session (or run from a local checkout with `go run ./bag-cli`)
bag-cli -training ./intent.yaml -interactive
```

## Roadmap

- [x] Core Go library (`Bag`, `Config`, `TrainingSet`, `Results`)
- [x] Declarative YAML training sets (`NewFromTrainingSetFile`)
- [x] Character and word n-gram tokenization
- [x] Inbound text normalization
- [x] CLI utility (`bag-cli`)
- [ ] Memory-mapped (`MMAP`) compiled model persistence

## GopherML Ecosystem

| Repository | Role |
| :--- | :--- |
| [`GopherML/neuralnetwork`](https://github.com/GopherML/neuralnetwork) | Core pure-Go compute, tensor, NEON CPU, and Apple Silicon Metal GPU engine |
| [`GopherML/onnx`](https://github.com/GopherML/onnx) | Go-native ONNX inference runtime and graph compiler |
| [`GopherML/llama`](https://github.com/GopherML/llama) | Llama LLM inference runtime for Go (CPU NEON & resident Metal GPU) |
| [`GopherML/bag`](https://github.com/GopherML/bag) | Bag-of-Words Naive Bayes NLP classifier and CLI |

## Development & License

Standard verification commands:

```sh
gofmt -l .
go vet ./...
go test -count=1 ./...
go test -count=1 -race ./...
```

Follow [AGENTS.md](AGENTS.md) and [STYLEGUIDE.md](STYLEGUIDE.md) for contributor and coding-agent conventions.

Licensed under the [MIT License](LICENSE).