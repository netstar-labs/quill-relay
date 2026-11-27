// Command mktar writes one release archive, a gzipped POSIX ustar stream, to standard output.
//
//	mktar -time 2006-01-02T15:04:05Z <directory>
//
// It exists so that the bytes of an archive, and so its line in SHA256SUMS, depend on the
// directory's names and contents and on the time given, and on nothing else: not on which tar
// the builder has (GNU tar and bsdtar end the numeric header fields differently), not on which
// gzip, not on the owners, modes or times of the files on the builder's disk. The release
// script runs it with the toolchain it pins, so the compressed bytes are the pinned
// toolchain's too.
//
// The directory and everything under it become entries in byte order of their slash-separated
// names, the directory first with a trailing slash. Every entry gets owner 0:0 with no names
// and the given time; a directory and a file with any execute bit get mode 0755, any other
// file 0644. The gzip header carries no name and no time. Anything that is neither a
// directory nor a regular file is refused.
package main

import (
	"archive/tar"
	"compress/gzip"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"time"
)

func main() {
	stamp := flag.String("time", "", "the time of every entry, RFC 3339")
	flag.Parse()
	if flag.NArg() != 1 || *stamp == "" {
		fmt.Fprintln(os.Stderr, "usage: mktar -time RFC3339 directory")
		os.Exit(2)
	}
	mtime, err := time.Parse(time.RFC3339, *stamp)
	if err != nil {
		fmt.Fprintln(os.Stderr, "mktar:", err)
		os.Exit(2)
	}
	if err := write(os.Stdout, flag.Arg(0), mtime); err != nil {
		fmt.Fprintln(os.Stderr, "mktar:", err)
		os.Exit(1)
	}
}

// write writes the archive of dir, with every entry stamped mtime, to w.
func write(w io.Writer, dir string, mtime time.Time) error {
	var names []string
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && !d.Type().IsRegular() {
			err = fmt.Errorf("%s is neither a directory nor a regular file", p)
		}
		if err == nil {
			names = append(names, filepath.ToSlash(p))
		}
		return err
	})
	if err != nil {
		return err
	}
	sort.Strings(names)

	zw := gzip.NewWriter(w) // a zero Header: no name, no time
	tw := tar.NewWriter(zw)
	for _, name := range names {
		info, err := os.Stat(filepath.FromSlash(name))
		if err != nil {
			return err
		}
		h := &tar.Header{Name: name, ModTime: mtime.UTC().Truncate(time.Second), Format: tar.FormatUSTAR}
		switch {
		case info.IsDir():
			h.Typeflag, h.Name, h.Mode = tar.TypeDir, name+"/", 0o755
		case info.Mode().Perm()&0o111 != 0:
			h.Typeflag, h.Mode, h.Size = tar.TypeReg, 0o755, info.Size()
		default:
			h.Typeflag, h.Mode, h.Size = tar.TypeReg, 0o644, info.Size()
		}
		if err := tw.WriteHeader(h); err != nil {
			return err
		}
		if h.Typeflag == tar.TypeDir {
			continue
		}
		f, err := os.Open(filepath.FromSlash(name))
		if err != nil {
			return err
		}
		_, err = io.Copy(tw, f)
		f.Close()
		if err != nil {
			return err
		}
	}
	if err := tw.Close(); err != nil {
		return err
	}
	return zw.Close()
}
