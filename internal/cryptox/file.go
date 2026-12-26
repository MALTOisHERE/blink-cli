package cryptox

import (
	"bytes"
	"encoding/json"
	"errors"
)

// fileHeaderLen is the fixed size of the name and type at the front of a
// packed file, so that the ciphertext's size doesn't tell the name's length.
const fileHeaderLen = 1024

var (
	ErrFileNameLen = errors.New("the file name is too long")
	ErrFileHeader  = errors.New("the file has no readable name")
)

type fileHeader struct {
	Name string `json:"name"`
	Type string `json:"type"`
}

// PackFile puts a file's name and type in front of its content, to be
// encrypted together: the server knows neither. Mirrors packFile() in
// public/shared/file.js - JSON filled up with spaces, then the content.
func PackFile(name, mimetype string, content []byte) ([]byte, error) {
	header, err := json.Marshal(fileHeader{Name: name, Type: mimetype})
	if err != nil {
		return nil, err
	}
	if len(header) > fileHeaderLen {
		return nil, ErrFileNameLen
	}
	padding := bytes.Repeat([]byte{' '}, fileHeaderLen-len(header))
	return bytes.Join([][]byte{header, padding, content}, nil), nil
}

// UnpackFile is the reverse of PackFile. The type is only of use to a browser.
func UnpackFile(packed []byte) (name string, content []byte, err error) {
	if len(packed) < fileHeaderLen {
		return "", nil, ErrFileHeader
	}
	var header fileHeader
	if err := json.Unmarshal(packed[:fileHeaderLen], &header); err != nil {
		return "", nil, ErrFileHeader
	}
	return header.Name, packed[fileHeaderLen:], nil
}
