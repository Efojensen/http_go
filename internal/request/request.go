package request

import (
	"bytes"
	"fmt"
	"io"
	"strconv"

	"github.com/EfoJensen/http_go/internal/headers"
)

var CRLF = []byte("\r\n")

// constant values to be used as errors during the parsing process
var ERROR_PARSER = fmt.Errorf("error parsing data")
var ERROR_MALFORMED_REQUEST_LINE = fmt.Errorf("malformed request line")
var ERROR_UNSUPPORTED_HTTP_VERSION = fmt.Errorf("unsupported HTTP version")

// enum to define the various states of the parser
// Why doesn't this language have built in enums?
type parserState string

const (
	StateInit    parserState = "init"
	StateDone    parserState = "done"
	StateBody    parserState = "body"
	StateError   parserState = "error"
	StateHeaders parserState = "headers"
)

// A struct to represent the first line of an HTTP request
type RequestLine struct {
	HttpVersion   string
	RequestTarget string
	Method        string
}

// The encompassing type which will be fleshed out to represent the full fields
// of an HTTP request
type Request struct {
	RequestLine RequestLine
	Headers     *headers.Headers
	Body        string
	state       parserState
}

func getIntHeader(headers *headers.Headers, name string, defaultValue int) int {
	valueStr, exists := headers.Get(name)
	if !exists {
		return defaultValue
	}

	value, err := strconv.Atoi(valueStr)
	if err != nil {
		return defaultValue
	}
	return value
}

// Constructor, sorta, to give us a new predefined HTTP request type/struct
func newRequest() *Request {
	return &Request{
		state:   StateInit,
		Headers: headers.NewHeaders(),
		Body:    "",
	}
}

func (r *Request) hasBody() bool {
	length := getIntHeader(r.Headers, "content-length", 0)
	return length > 0
}

// General parse method for the HTTP request
// This below is the STATE MACHINE!
func (r *Request) parse(data []byte) (int, error) {
	// Keeps track of how many bytes have been read and initially initialized to 0
	read := 0
outer:
	// An infinite loop that breaks when certain conditions are met
	for {
		currentData := data[read:]
		if len(currentData) == 0 {
			break
		}
		// Using the state of the HTTP request to know what we should do in each case
		switch r.state {
		case StateError:
			// In case of an error, return 0 bytes read and the ERROR_PARSER error
			return 0, ERROR_PARSER
		case StateInit:
			// In the case of StateInit, which is the original state of the HTTP request struct
			// as per this code base
			rl, n, err := parseRequestLine(currentData)
			if err != nil {
				r.state = StateError
				return 0, err
			}
			if n == 0 {
				break outer
			}
			r.RequestLine = *rl
			read += n

			r.state = StateHeaders
		case StateDone:
			break outer
		case StateHeaders:
			n, done, err := r.Headers.Parse(currentData)
			if err != nil {
				r.state = StateError
				return 0, err
			}

			if n == 0 {
				break outer
			}

			read += n
			if done {
				if r.hasBody() {
					r.state = StateBody
				} else {
					r.state = StateDone
				}
			}
		case StateBody:
			length := getIntHeader(r.Headers, "content-length", 0)
			if length == 0 {
				panic("chunk not implemented")
			}
			remaining := min(length - len(r.Body), len(currentData))
			r.Body += string(currentData[:remaining])

			read += remaining

			if len(r.Body) == length {
				r.state = StateDone
			}

		default:
			panic("we are not as good as we think we are")
		}
	}
	return read, nil
}

func (r *Request) done() bool {
	return r.state == StateDone || r.state == StateError
}

func parseRequestLine(b []byte) (*RequestLine, int, error) {
	// Find the index of the series of bits that represent a CRLF
	idx := bytes.Index(b, CRLF)
	// If we do not find such an index, meaning there is no CRLF, we return nil, 0, nil
	// where 0 in this case, I think, refers to the number of bits read
	if idx == -1 {
		return nil, 0, nil
	}

	// Keep track of the start line which is done by slicing from the beginning of the
	// byte array up until the index of the CRLF
	startLine := b[:idx]
	read := idx + len(CRLF)

	// Split the start line into slices which are separated by whitespaces
	/*
		GET /prime/ 1.1
	*/
	// It splits the above http request line into 3 in this case
	parts := bytes.Split(startLine, []byte(" "))
	if len(parts) != 3 {
		return nil, 0, ERROR_MALFORMED_REQUEST_LINE
	}

	httpParts := bytes.Split(parts[2], []byte("/"))
	if len(httpParts) != 2 || string(httpParts[0]) != "HTTP" || string(httpParts[1]) != "1.1" {
		return nil, 0, ERROR_MALFORMED_REQUEST_LINE
	}

	rl := &RequestLine{
		Method:        string(parts[0]),
		RequestTarget: string(parts[1]),
		HttpVersion:   string(httpParts[1]),
	}

	return rl, read, nil
}

// The only public function in this module that we will pass the TCP conn which implements the Reader interface to
func RequestFromReader(reader io.Reader) (*Request, error) {
	// initializing a new HTTP request type
	request := newRequest()

	// empty buffer of 1KB(1024 bytes)
	buf := make([]byte, 1024)
	bufLen := 0

	// while the internal state of the HTTP request is not done
	for !request.done() {
		// Read into the buffer from the index of bufLen to the end of the buffer if need be
		// The Read method returns an error if one occurred and the number of bytes(or data) written
		n, err := reader.Read(buf[bufLen:])
		if err != nil {
			return nil, err
		}

		// increment the bufLen variable by the number of bytes that were written to the buffer
		bufLen += n
		// returns the number of bytes read and an error if any
		readN, err := request.parse(buf[:bufLen])
		if err != nil {
			return nil, err
		}

		copy(buf, buf[readN:bufLen])
		bufLen -= readN
	}

	return request, nil
}
