package main

import (
	"archive/zip"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

const (
	packagePath = "build/deckmate-plugin.zip"
	coreEntry   = "deckmate-plugin/bin/deckmate-core"
)

var files = []struct{ source, entry string }{
	{"build/linux-amd64/deckmate-core", coreEntry},
	{"decky-plugin/dist/index.js", "deckmate-plugin/dist/index.js"},
	{"decky-plugin/dist/index.js.map", "deckmate-plugin/dist/index.js.map"},
	{"decky-main/main.py", "deckmate-plugin/main.py"},
	{"decky-plugin/package.json", "deckmate-plugin/package.json"},
	{"decky-plugin/plugin.json", "deckmate-plugin/plugin.json"},
	{"LICENSE", "deckmate-plugin/LICENSE"},
	{"README.md", "deckmate-plugin/README.md"},
}

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: deckmate-package <repository-root>")
		os.Exit(2)
	}
	if err := packagePlugin(os.Args[1]); err != nil {
		fmt.Fprintf(os.Stderr, "package DeckMate: %v\n", err)
		os.Exit(1)
	}
	fmt.Println(packagePath)
}

func packagePlugin(root string) error {
	destination := filepath.Join(root, packagePath)
	archive, err := os.CreateTemp(filepath.Dir(destination), ".deckmate-plugin-*.zip")
	if err != nil {
		return err
	}
	defer os.Remove(archive.Name())
	defer archive.Close()

	writer := zip.NewWriter(archive)
	for _, file := range files {
		if err := addFile(writer, filepath.Join(root, file.source), file.entry); err != nil {
			return fmt.Errorf("add %s: %w", file.source, err)
		}
	}
	if err := writer.Close(); err != nil {
		return err
	}
	if err := verifyArchive(archive); err != nil {
		return err
	}
	if err := archive.Chmod(0o644); err != nil {
		return err
	}
	if err := archive.Close(); err != nil {
		return err
	}
	return os.Rename(archive.Name(), destination)
}

func addFile(writer *zip.Writer, path, entry string) error {
	source, err := os.Open(path)
	if err != nil {
		return err
	}
	defer source.Close()
	info, err := source.Stat()
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return errors.New("expected a regular file")
	}
	header, err := zip.FileInfoHeader(info)
	if err != nil {
		return err
	}
	header.Name = entry
	header.Method = zip.Deflate
	destination, err := writer.CreateHeader(header)
	if err != nil {
		return err
	}
	_, err = io.Copy(destination, source)
	return err
}

func verifyArchive(archive *os.File) error {
	info, err := archive.Stat()
	if err != nil {
		return err
	}
	reader, err := zip.NewReader(archive, info.Size())
	if err != nil {
		return err
	}
	for _, entry := range reader.File {
		if entry.Name == coreEntry && entry.Mode().Perm()&0o111 == 0 {
			return errors.New("packaged core is not executable")
		}
		source, err := entry.Open()
		if err != nil {
			return fmt.Errorf("open %s: %w", entry.Name, err)
		}
		_, readErr := io.Copy(io.Discard, source)
		if err := errors.Join(readErr, source.Close()); err != nil {
			return fmt.Errorf("verify %s: %w", entry.Name, err)
		}
	}
	return nil
}
