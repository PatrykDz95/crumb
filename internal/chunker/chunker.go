package chunker

import (
	"crypto/sha256"
	"io"
	"os"
)

type Chunk struct {
	Hash [32]byte
	Data []byte
}

func SplitFile(path string, chunkSize int) ([]Chunk, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var chunks []Chunk
	buf := make([]byte, chunkSize)
	for {
		n, err := file.Read(buf)
		if n > 0 {
			chunk := Chunk{
				Hash: sha256.Sum256(buf[:n]),
				Data: append([]byte(nil), buf[:n]...),
			}
			chunks = append(chunks, chunk)
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
	}
	return chunks, nil
}
