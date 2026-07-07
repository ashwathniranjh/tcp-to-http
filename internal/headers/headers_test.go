package headers

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHeaderparse(t *testing.T) {
	headers := NewHeaders()
	data := []byte("Host: localhost:42069\r\nFooFoo:    Barbar     \r\n\r\n")
	n, done, err := headers.Parse(data)
	require.NoError(t, err)
	require.NotNil(t, headers)
	host, ok1 := headers.Get("HOST")
	foofoo, ok2 := headers.Get("FooFoo")
	missingkey, ok3 := headers.Get("MissingKey")
	assert.True(t, ok1)
	assert.True(t, ok2)
	assert.False(t, ok3)
	assert.Equal(t, "localhost:42069", host)
	assert.Equal(t, "Barbar", foofoo)
	assert.Equal(t, "", missingkey)
	assert.Equal(t, 49, n)
	assert.True(t, done)

	// Test: Invalid spacing header
	headers = NewHeaders()
	data = []byte("H©st: localhost:42069\r\n\r\n")
	n, done, err = headers.Parse(data)
	require.Error(t, err)
	assert.Equal(t, 0, n)
	assert.False(t, done)

	headers = NewHeaders()
	data = []byte("Host: localhost:42069\r\nSet-Person: lane-loves-go\r\nSet-Person: prime-loves-zig\r\nSet-Person: tj-loves-ocaml\r\n\r\n")
	n, done, err = headers.Parse(data)
	require.NoError(t, err)
	require.NotNil(t, headers)
	host, ok1 = headers.Get("HOST")
	setperson, ok2 := headers.Get("Set-Person")

	assert.True(t, ok1)
	assert.True(t, ok2)

	assert.Equal(t, "localhost:42069", host)
	assert.Equal(t, "lane-loves-go,prime-loves-zig,tj-loves-ocaml", setperson)
	assert.True(t, done)
}
