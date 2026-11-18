package knowledge

import (
	"math"
	"sort"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

// BM25 parameters: k1 sets how quickly repeating a term stops adding to a
// passage's score, b how much a long passage is marked down for its length.
const (
	bm25K1 = 1.2
	bm25B  = 0.75
)

type (
	// Index ranks a fixed set of passages for a query. It is built once and
	// read concurrently; a changed set is a new Index.
	Index struct {
		docs     []indexedDoc
		df       map[string]int
		avgLen   float64
		postings map[string][]posting
	}

	indexedDoc struct {
		id     uint64
		length int
	}

	posting struct {
		doc  int
		freq int
	}

	// Hit is one passage a query matched, best first.
	Hit struct {
		ID    uint64
		Score float64
	}
)

// NewIndex indexes passages by ID.
func NewIndex(ids []uint64, texts []string) *Index {
	ix := &Index{
		docs:     make([]indexedDoc, len(ids)),
		df:       map[string]int{},
		postings: map[string][]posting{},
	}

	total := 0
	for i, id := range ids {
		terms := Terms(texts[i])
		freq := map[string]int{}
		for _, t := range terms {
			freq[t]++
		}
		for t, f := range freq {
			ix.df[t]++
			ix.postings[t] = append(ix.postings[t], posting{doc: i, freq: f})
		}
		ix.docs[i] = indexedDoc{id: id, length: len(terms)}
		total += len(terms)
	}
	if len(ids) > 0 {
		ix.avgLen = float64(total) / float64(len(ids))
	}
	return ix
}

// Len is how many passages the index holds.
func (ix *Index) Len() int { return len(ix.docs) }

// Search returns at most limit passages that share a term with the query,
// best first; passages that score the same keep the order they were indexed
// in.
func (ix *Index) Search(query string, limit int) []Hit {
	if ix == nil || len(ix.docs) == 0 || limit <= 0 {
		return nil
	}

	n := float64(len(ix.docs))
	scores := map[int]float64{}
	seen := map[string]bool{}
	for _, t := range Terms(query) {
		if seen[t] {
			continue
		}
		seen[t] = true

		df := float64(ix.df[t])
		if df == 0 {
			continue
		}
		idf := math.Log(1 + (n-df+0.5)/(df+0.5))
		for _, p := range ix.postings[t] {
			f := float64(p.freq)
			lengthNorm := 1 - bm25B + bm25B*float64(ix.docs[p.doc].length)/ix.avgLen
			scores[p.doc] += idf * f * (bm25K1 + 1) / (f + bm25K1*lengthNorm)
		}
	}

	hits := make([]int, 0, len(scores))
	for d := range scores {
		hits = append(hits, d)
	}
	sort.Slice(hits, func(i, j int) bool {
		if scores[hits[i]] != scores[hits[j]] {
			return scores[hits[i]] > scores[hits[j]]
		}
		return hits[i] < hits[j]
	})
	if len(hits) > limit {
		hits = hits[:limit]
	}

	out := make([]Hit, len(hits))
	for i, d := range hits {
		out[i] = Hit{ID: ix.docs[d].id, Score: scores[d]}
	}
	return out
}

// stopwords are English words too common to tell passages apart.
var stopwords = func() map[string]bool {
	m := map[string]bool{}
	for _, w := range strings.Fields(`a an and are as at be but by for from has have how i if in into is it its
		of on or that the their then there these they this to was we were what when where which who why will
		with you your do does did can could should would our not no so than too very`) {
		m[w] = true
	}
	return m
}()

// singular folds a regular English plural onto its singular, so "refunds"
// matches "refund" and "policies" matches "policy". Words of four letters or
// fewer, and words ending in "ss", "us" or "is", are left alone.
func singular(t string) string {
	n := len(t)
	switch {
	case n <= 4:
		return t
	case strings.HasSuffix(t, "ies"):
		return t[:n-3] + "y"
	case strings.HasSuffix(t, "sses"), strings.HasSuffix(t, "xes"), strings.HasSuffix(t, "zes"),
		strings.HasSuffix(t, "ches"), strings.HasSuffix(t, "shes"):
		return t[:n-2]
	case strings.HasSuffix(t, "ss"), strings.HasSuffix(t, "us"), strings.HasSuffix(t, "is"):
		return t
	case strings.HasSuffix(t, "s"):
		return t[:n-1]
	}
	return t
}

// Terms splits text into the terms the index matches on: lower-case words
// and numbers with accents removed, so "Café" and "cafe" match, plurals
// folded onto their singular, and common English words left out.
func Terms(text string) []string {
	folded := norm.NFD.String(text)

	var (
		out []string
		b   strings.Builder
	)
	flush := func() {
		if b.Len() == 0 {
			return
		}
		t := b.String()
		b.Reset()
		if stopwords[t] {
			return
		}
		out = append(out, singular(t))
	}

	for _, r := range folded {
		switch {
		case unicode.Is(unicode.Mn, r):
			// a combining accent: dropped, the letter it sat on stays
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			b.WriteRune(unicode.ToLower(r))
		default:
			flush()
		}
	}
	flush()
	return out
}
