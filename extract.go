// Copyright (c) 2024-2026 sewn <sewn@disroot.org>
// SPDX-License-Identifier: ISC

package main

import (
	"archive/zip"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/sewnie/otoko/bandcamp"
)

func extractAlbum(
	item *bandcamp.Item,
	src *os.File, dir string,
) error {
	s, err := src.Stat()
	if err != nil {
		return err
	}

	r, err := zip.NewReader(src, s.Size())
	if err != nil {
		return err
	}

	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	for i, f := range r.File {
		if f.FileInfo().IsDir() {
			return errors.New("unexpected directory")
		}

		// This is incredibly fragile. Rather than using Sscanf or using
		// a regexp expression, directly rely on the Bandcamp archival
		// order to assume the location of tracks
		name := f.Name
		if i <= len(item.Tracks)-1 {
			t := &item.Tracks[i]
			name = fmt.Sprintf("%02d %s.%s",
				t.Number, sanitizer.Replace(t.Title), filepath.Ext(f.Name))
		} else if !strings.HasPrefix(name, "cover.") {
			log.Println("Warning: unrecognized filepath:", name)
		}
		// Pass filename as-is otherwise

		dst, err := os.OpenFile(filepath.Join(dir, name),
			os.O_WRONLY|os.O_CREATE|os.O_TRUNC, f.Mode())
		if err != nil {
			return err
		}

		z, err := f.Open()
		if err != nil {
			dst.Close()
			return err
		}

		_, err = io.Copy(dst, z)
		dst.Close()
		z.Close()
		if err != nil {
			return err
		}
	}

	return nil
}
