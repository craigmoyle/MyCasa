package file

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"errors"
	"io"
	"log"
	"os"
	"path"
	"path/filepath"
	"strings"
)

// Archive writes a zip, tar or tar.gz to a stream.
type Archive struct {
	zip *zip.Writer
	tar *tar.Writer
	gz  *gzip.Writer
}

// NewArchive returns the file extension and the writer for format. Nothing reaches w before the first entry.
func NewArchive(format string, w io.Writer) (string, *Archive, error) {
	switch format {
	case "zip", "":
		return ".zip", &Archive{zip: zip.NewWriter(w)}, nil
	case "tar":
		return ".tar", &Archive{tar: tar.NewWriter(w)}, nil
	case "targz":
		gz := gzip.NewWriter(w)
		return ".tar.gz", &Archive{tar: tar.NewWriter(gz), gz: gz}, nil
	default:
		return "", nil, errors.New("format not implemented")
	}
}

func (a *Archive) Close() error {
	if a.zip != nil {
		return a.zip.Close()
	}
	err := a.tar.Close()
	if a.gz != nil {
		err = errors.Join(err, a.gz.Close())
	}
	return err
}

// already compressed: deflating them again costs CPU and saves nothing
var storedExtensions = map[string]bool{
	".7z": true, ".avi": true, ".br": true, ".bz2": true, ".cab": true, ".docx": true, ".gif": true, ".gz": true,
	".jar": true, ".jpeg": true, ".jpg": true, ".lz": true, ".lz4": true, ".lzma": true, ".m4v": true, ".mov": true,
	".mp3": true, ".mp4": true, ".mpeg": true, ".mpg": true, ".png": true, ".pptx": true, ".rar": true, ".sz": true,
	".tbz2": true, ".tgz": true, ".tsz": true, ".txz": true, ".xlsx": true, ".xz": true, ".zip": true, ".zipx": true,
}

// write adds one directory or regular file; content is only read for a file.
func (a *Archive) write(name string, info os.FileInfo, content io.Reader) error {
	// an entry must never point outside the folder it is unpacked into
	name = strings.TrimPrefix(path.Clean("/"+name), "/")
	if info.IsDir() {
		name += "/"
	}

	var w io.Writer
	if a.zip != nil {
		header, err := zip.FileInfoHeader(info)
		if err != nil {
			return err
		}
		header.Name = name
		if !info.IsDir() && !storedExtensions[strings.ToLower(path.Ext(name))] {
			header.Method = zip.Deflate
		}
		if w, err = a.zip.CreateHeader(header); err != nil {
			return err
		}
	} else {
		header, err := tar.FileInfoHeader(info, "")
		if err != nil {
			return err
		}
		header.Name = name
		if err := a.tar.WriteHeader(header); err != nil {
			return err
		}
		w = a.tar
	}

	if info.IsDir() {
		return nil
	}
	_, err := io.Copy(w, content)
	return err
}

// AddFile adds path, and everything below it, named relative to commonPath. Symlinks are followed.
func AddFile(ar *Archive, path, commonPath string) error {
	info, err := os.Stat(path)
	if err != nil {
		return err
	}

	if !info.IsDir() && !info.Mode().IsRegular() {
		return nil
	}

	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()

	if clean := filepath.Clean(path); clean != commonPath {
		filename := strings.TrimPrefix(clean, commonPath)
		filename = strings.TrimPrefix(filename, string(filepath.Separator))
		if err := ar.write(filename, info, file); err != nil {
			return err
		}
	}

	if info.IsDir() {
		names, err := file.Readdirnames(0)
		if err != nil {
			return err
		}

		for _, name := range names {
			err = AddFile(ar, filepath.Join(path, name), commonPath)
			if err != nil {
				log.Printf("Failed to archive %v", err)
			}
		}
	}

	return nil
}
