package gotr

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"sync"

	"github.com/leoviggiano/gotr/internal/parser"
	"github.com/leoviggiano/gotr/internal/scanner"
)

type Translator interface {
	// Register reads the translation file at jsonPath and registers it under identifier.
	Register(identifier, jsonPath string) error
	// RegisterBytes registers a translation JSON already in memory (for instance one embedded with go:embed).
	RegisterBytes(identifier string, data []byte) error
	// RegisterFS reads the translation file name from fsys (for instance an embed.FS) and registers it.
	RegisterFS(identifier string, fsys fs.FS, name string) error
	Get(args Args) string
}

type translator struct {
	mu                sync.RWMutex
	defaultIdentifier string
	templates         map[string]map[string]template
}

type option func(*translator) error

var (
	errDefaultAlreadyRegistered = errors.New("default identifier already registered")
)

func WithDefault(identifier, jsonPath string) option {
	return func(t *translator) error {
		if err := t.setDefault(identifier); err != nil {
			return err
		}

		return t.Register(identifier, jsonPath)
	}
}

// WithDefaultBytes sets the default identifier from a translation JSON already in memory.
func WithDefaultBytes(identifier string, data []byte) option {
	return func(t *translator) error {
		if err := t.setDefault(identifier); err != nil {
			return err
		}

		return t.RegisterBytes(identifier, data)
	}
}

// WithDefaultFS sets the default identifier from the translation file name in fsys.
func WithDefaultFS(identifier string, fsys fs.FS, name string) option {
	return func(t *translator) error {
		if err := t.setDefault(identifier); err != nil {
			return err
		}

		return t.RegisterFS(identifier, fsys, name)
	}
}

func (t *translator) setDefault(identifier string) error {
	if t.defaultIdentifier != "" && identifier != t.defaultIdentifier {
		return errDefaultAlreadyRegistered
	}

	t.defaultIdentifier = identifier
	return nil
}

func NewTranslator(options ...option) (Translator, error) {
	t := &translator{
		templates: make(map[string]map[string]template),
	}

	for _, option := range options {
		err := option(t)
		if err != nil {
			return nil, err
		}
	}

	return t, nil
}

func (t *translator) Register(identifier, jsonPath string) error {
	file, err := os.ReadFile(jsonPath)
	if err != nil {
		return err
	}

	return t.RegisterBytes(identifier, file)
}

func (t *translator) RegisterFS(identifier string, fsys fs.FS, name string) error {
	file, err := fs.ReadFile(fsys, name)
	if err != nil {
		return err
	}

	return t.RegisterBytes(identifier, file)
}

func (t *translator) RegisterBytes(identifier string, data []byte) error {
	var v map[string]any
	err := json.Unmarshal(data, &v)
	if err != nil {
		return err
	}

	jsonTree, err := scanner.Scan(v)
	if err != nil {
		return err
	}

	t.mu.Lock()
	defer t.mu.Unlock()

	lang, ok := t.templates[identifier]
	if !ok {
		lang = make(map[string]template)
		t.templates[identifier] = lang
	}

	isDefault := t.defaultIdentifier == identifier

	for _, path := range jsonTree {
		k, err := parser.Parse(v, path)
		if err != nil {
			return err
		}

		tpl, err := newTemplate(k)
		if err != nil {
			return err
		}

		lang[path] = tpl

		if isDefault {
			lang[tpl.Singular] = tpl
			// Backfill non-default identifiers that were registered before the default.
			for otherID, otherLang := range t.templates {
				if otherID == identifier {
					continue
				}
				if otherTpl, ok := otherLang[path]; ok {
					otherLang[tpl.Singular] = otherTpl
				}
			}
		} else {
			defaultLang, ok := t.templates[t.defaultIdentifier]
			if ok {
				if defaultTpl, ok := defaultLang[path]; ok {
					lang[defaultTpl.Singular] = tpl
				}
			}
		}
	}

	return nil
}

// Get returns the translation for the given path or text and identifier.
func (t *translator) Get(args Args) string {
	t.mu.RLock()
	defer t.mu.RUnlock()

	identifiedTranslator, ok := t.templates[args.Identifier]
	if !ok {
		return t.defaultGet(args)
	}

	tpl, ok := identifiedTranslator[args.Localizer]
	if !ok {
		return t.defaultGet(args)
	}

	return tpl.apply(args)
}

func (t *translator) defaultGet(args Args) string {
	identifiedTranslator, ok := t.templates[t.defaultIdentifier]
	if !ok {
		return args.apply(args.Localizer)
	}

	tpl, ok := identifiedTranslator[args.Localizer]
	if !ok {
		return args.apply(args.Localizer)
	}

	return tpl.apply(args)
}
