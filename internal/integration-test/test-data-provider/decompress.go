package testdataprovider

import (
	"bytes"
	"compress/gzip"
	"io"
	"os"
	"sync"
)

const maxBytes = 10 * 1024 * 1024 // 10 MB limit
const bufferSize = 64 * 1024      // 64 KB

func DecompressGz(inputPath string) ([]byte, error) {
	file, err := os.Open(inputPath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	gzReader, err := gzip.NewReader(file)
	if err != nil {
		return nil, err
	}

	pr, pw := io.Pipe()
	var wg sync.WaitGroup
	var readErr error
	wg.Add(1)

	go func() {
		defer wg.Done()
		defer pw.Close()
		buf := make([]byte, bufferSize)
		for {
			n, err := gzReader.Read(buf)
			if n > 0 {
				if _, writeErr := pw.Write(buf[:n]); writeErr != nil {
					readErr = writeErr
					return
				}
			}
			if err != nil {
				if err != io.EOF {
					readErr = err
					_ = pw.CloseWithError(err)
				}
				return
			}
		}
	}()

	var outBuf bytes.Buffer
	if _, err := io.CopyN(&outBuf, pr, maxBytes); err != nil && err != io.EOF {
		_ = pr.CloseWithError(err)
		wg.Wait()
		_ = gzReader.Close()
		return nil, err
	}
	wg.Wait()
	if closeErr := gzReader.Close(); closeErr != nil && readErr == nil {
		readErr = closeErr
	}
	if readErr != nil {
		return nil, readErr
	}
	return outBuf.Bytes(), nil
}
