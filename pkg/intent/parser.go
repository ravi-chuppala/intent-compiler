package intent

import (
	"fmt"
	"os"

	"github.com/ravi/intent-compiler/pkg/model"
	"gopkg.in/yaml.v3"
)

// Parser reads and validates intent YAML files.
type Parser struct{}

func NewParser() *Parser {
	return &Parser{}
}

// ParseFile reads an intent from a YAML file.
func (p *Parser) ParseFile(path string) (*model.Intent, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading intent file: %w", err)
	}
	return p.Parse(data)
}

// Parse reads an intent from raw YAML bytes.
func (p *Parser) Parse(data []byte) (*model.Intent, error) {
	var intent model.Intent
	if err := yaml.Unmarshal(data, &intent); err != nil {
		return nil, fmt.Errorf("parsing intent YAML: %w", err)
	}
	if err := intent.Validate(); err != nil {
		return nil, fmt.Errorf("validating intent: %w", err)
	}
	return &intent, nil
}

// ParseMulti reads multiple intents from a YAML file (multi-document).
func (p *Parser) ParseMulti(data []byte) ([]*model.Intent, error) {
	decoder := yaml.NewDecoder(
		newByteReader(data),
	)
	var intents []*model.Intent
	for {
		var intent model.Intent
		err := decoder.Decode(&intent)
		if err != nil {
			if err.Error() == "EOF" {
				break
			}
			return nil, fmt.Errorf("parsing multi-document YAML: %w", err)
		}
		if intent.Kind == "" {
			continue
		}
		if err := intent.Validate(); err != nil {
			return nil, fmt.Errorf("validating intent %q: %w", intent.Metadata.Name, err)
		}
		intents = append(intents, &intent)
	}
	return intents, nil
}

type byteReader struct {
	data []byte
	pos  int
}

func newByteReader(data []byte) *byteReader {
	return &byteReader{data: data}
}

func (r *byteReader) Read(p []byte) (int, error) {
	if r.pos >= len(r.data) {
		return 0, fmt.Errorf("EOF")
	}
	n := copy(p, r.data[r.pos:])
	r.pos += n
	return n, nil
}
