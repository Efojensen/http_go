package headers

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHeaderProtocol(t *testing.T) {
	// Test: Valid single header
	headers := NewHeaders()
	data := []byte("Host: localhost:42069\r\nFooFoo:   barbar\r\n\r\n")
	n, done, err := headers.Parse(data)
	require.NoError(t, err)
	require.NotNil(t, headers)
	val, _ := headers.Get("Host")
	assert.Equal(t, "localhost:42069", val)
	val, _ = headers.Get("FooFoo")
	assert.Equal(t, "barbar",val)
	val, _ = headers.Get("MissingKey")
	assert.Equal(t, "", val)
	assert.Equal(t, 43, n)
	assert.True(t, done)

	// Test: Invalid spacing header
	headers = NewHeaders()
	data = []byte("    Host   : localhost:42069      \r\n\r\n")
	n, done, err = headers.Parse(data)
	require.Error(t, err)
	assert.Equal(t, 0, n)
	assert.False(t, done)

	// Test: Invalid characters in field name
	headers = NewHeaders()
	data = []byte("H@st: localhost:42069\r\n\r\n")
	n, done, err = headers.Parse(data)
	require.Error(t, err)
	assert.Equal(t, 0, n)
	assert.False(t, done)

	// Test: Multiple headers of the same name
	headers = NewHeaders()
	data = []byte("SetPerson: lane-loves-go\r\nSetPerson: prime-loves-zig\r\nSetPerson: tj-loves-ocaml\r\n\r\n")
	n, done, err = headers.Parse(data)
	require.NoError(t, err)
	require.NotNil(t, headers)
	val, _ = headers.Get("SetPerson")
	assert.Equal(t, "lane-loves-go, prime-loves-zig, tj-loves-ocaml", val)
}