package search

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
	"unicode"

	"github.com/blevesearch/bleve/v2"
	"github.com/blevesearch/bleve/v2/analysis/analyzer/custom"
	"github.com/blevesearch/bleve/v2/analysis/tokenizer/whitespace"
	"github.com/rhnvrm/exchange-circulars/internal/models"
)

// The original records stay in appState. Only postings and positions go on disk.
type Index struct {
	vocabulary map[string]bool
	store      bleve.Index
	browse     Result
	path       string
	docs       []*models.Circular
	byID       map[string]*models.Circular
}

var fields = []struct {
	name   string
	weight float64
}{
	{"reference", 12}, {"stock", 10}, {"title", 8}, {"tag", 6}, {"description", 4}, {"points", 3}, {"body", 1},
}
var settlement = regexp.MustCompile(`\bt\s*\+\s*([0-9]+)\b`)
var derivatives = regexp.MustCompile(`\b(f\s*&\s*o|futures? (and|&) options?)\b`)

func normalize(s string) string {
	s = strings.ToLower(s)
	if strings.Contains(s, "+") {
		s = settlement.ReplaceAllString(s, "tplus$1")
	}
	if strings.Contains(s, "&") || strings.Contains(s, "future") {
		s = derivatives.ReplaceAllString(s, "fando")
	}
	return strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return r
		}
		return ' '
	}, s)
}

var nseFile = regexp.MustCompile(`(?i)^([a-z]+)([0-9]{4,})$`)

func reference(c *models.Circular) string {
	file := c.DocumentCode()
	ref := strings.Join([]string{c.CircularID, c.CircularNo, c.ISIN, file}, " ")
	// Match both the archive filename and common slash-separated NSE references.
	if c.Source == "nse" && nseFile.MatchString(file) {
		ref += " " + nseFile.ReplaceAllString(file, "NSE/$1/$2")
	}
	return ref
}

func document(c *models.Circular) map[string]string {
	return map[string]string{
		"reference": normalize(reference(c)), "title": normalize(c.Title), "stock": normalize(strings.Join(c.Stocks, " ")),
		"tag": normalize(strings.Join(c.Tags, " ")), "description": normalize(c.Description),
		"points": normalize(strings.Join(c.KeyPoints, " ")), "body": normalize(c.RawContent),
	}
}

// Open reuses only a complete generation with matching fields and schema.
func Open(root string, docs []*models.Circular, previous *Index) (*Index, error) {
	h := sha256.New()
	enc := json.NewEncoder(h)
	// Bump this version whenever the analyzer or field mapping changes.
	enc.Encode("register-v2")
	x := &Index{vocabulary: make(map[string]bool), docs: docs, byID: make(map[string]*models.Circular, len(docs))}
	for _, c := range docs {
		if c.CircularID == "" || x.byID[c.CircularID] != nil {
			return nil, fmt.Errorf("missing or duplicate circular ID %q", c.CircularID)
		}
		x.byID[c.CircularID] = c
		for word := range strings.FieldsSeq(normalize(c.Title + " " + strings.Join(c.Stocks, " "))) {
			if correctable.MatchString(word) && !x.vocabulary[word] {
				x.vocabulary[strings.Clone(word)] = true
			}
		}
		if err := enc.Encode([]any{reference(c), c.Title, c.Description, c.Tags, c.Stocks, c.KeyPoints, c.RawContent}); err != nil {
			return nil, err
		}
	}
	// Cache unfiltered counts once per snapshot. Find only slices this immutable result.
	x.browse = x.filterAll()
	x.path = filepath.Join(root, fmt.Sprintf("%x", h.Sum(nil)))
	if previous != nil && previous.path == x.path {
		x.store = previous.store
		return x, nil
	}
	if err := os.MkdirAll(root, 0700); err != nil {
		return nil, err
	}
	if _, err := os.Stat(x.path); err == nil {
		if err = x.open(); err == nil {
			log.Print("Reused Bleve index")
			return x, nil
		}
		log.Printf("Rebuilding invalid search index: %v", err)
		// Preserve the failed generation for inspection.
		if err = os.Rename(x.path, x.path+fmt.Sprintf(".invalid-%d", time.Now().UnixNano())); err != nil {
			return nil, err
		}
	}
	tmp, err := os.MkdirTemp(root, "build-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(tmp)
	path := filepath.Join(tmp, "index")
	if err = build(path, docs); err != nil {
		return nil, err
	}
	if err = os.Rename(path, x.path); err != nil {
		return nil, err
	}
	if err = x.open(); err != nil {
		return nil, err
	}
	return x, nil
}

func (x *Index) open() error {
	b, err := bleve.OpenUsing(x.path, map[string]interface{}{"read_only": true})
	if err != nil {
		return err
	}
	n, err := b.DocCount()
	if err != nil || n != uint64(len(x.docs)) {
		b.Close()
		return fmt.Errorf("unexpected document count %d, expected %d (%v)", n, len(x.docs), err)
	}
	x.store = b
	return nil
}

func build(path string, docs []*models.Circular) error {
	m := bleve.NewIndexMapping()
	if err := m.AddCustomAnalyzer("words", map[string]interface{}{"type": custom.Name, "tokenizer": whitespace.Name}); err != nil {
		return err
	}
	m.DefaultMapping.Dynamic = false
	for _, field := range fields {
		f := bleve.NewTextFieldMapping()
		f.Analyzer = "words"
		f.Store = false
		f.IncludeTermVectors = true
		f.IncludeInAll = false
		f.DocValues = false
		m.DefaultMapping.AddFieldMappingsAt(field.name, f)
	}
	b, err := bleve.New(path, m)
	if err != nil {
		return err
	}
	batch := b.NewBatch()
	for _, doc := range docs {
		if err = batch.Index(doc.CircularID, document(doc)); err != nil {
			break
		}
		if batch.Size() >= 250 {
			if err = b.Batch(batch); err != nil {
				break
			}
			batch = b.NewBatch()
		}
	}
	if err == nil && batch.Size() > 0 {
		err = b.Batch(batch)
	}
	if e := b.Close(); err == nil {
		err = e
	}
	return err
}

func (x *Index) Close() error { return x.store.Close() }

func (x *Index) Shares(y *Index) bool { return x.store == y.store }

func (x *Index) Retire() {
	if err := x.Close(); err != nil {
		log.Print(err)
		return
	}
	if err := os.RemoveAll(x.path); err != nil {
		log.Print(err)
	}
}
