// Package tokenizer measures startup text without a network or a runtime data file.
package tokenizer

import (
	"sync"

	"github.com/tiktoken-go/tokenizer"
)

const Encoding = "o200k_base"

// The codec's ranks are compiled into the dependency. Encode and Count only
// read them, so all callers can share one compiled splitter.
var base = sync.OnceValues(func() (tokenizer.Codec, error) {
	return tokenizer.Get(tokenizer.O200kBase)
})

func Encode(text string) ([]uint, error) {
	c, err := base()
	if err != nil {
		return nil, err
	}
	ids, _, err := c.Encode(text)
	return ids, err
}

func Count(text string) (int, error) {
	c, err := base()
	if err != nil {
		return 0, err
	}
	return c.Count(text)
}
