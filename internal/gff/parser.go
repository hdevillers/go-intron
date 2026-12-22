package gff

import (
	"bufio"
	"compress/gzip"
	"io"
	"os"
)

func Parse(r io.Reader) (*Annotation, error) {
	return &Annotation{}, nil
}

func decompress(r io.Reader) (io.Reader, error) {
	br := bufio.NewReader(r)
	magic, err := br.Peek(2)
	if err != nil && err != io.EOF {
		return nil, err
	}
	if len(magic) == 2 && magic[0] == 0x1f && magic[1] == 0x8b {
		return gzip.NewReader(br)
	}
	return br, nil
}

func Open(path string) (*Annotation, error) {
	fh, err := os.Open(path)
	if err != nil {
		return &Annotation{}, err
	}
	defer fh.Close()

	r, err := decompress(fh)
	if err != nil {
		return nil, err
	}
	if c, ok := r.(io.Closer); ok { // le lecteur gzip, pas le bufio
		defer c.Close()
	}
	return Parse(r)
}
