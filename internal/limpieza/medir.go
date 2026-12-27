package limpieza

import (
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"github.com/Diego777rey/ultron-airdrop-cache/internal/sistema"
)

// Measure suma lo que ocupa p en disco, contando una vez los enlaces duros.
func Measure(p string) (size int64, last time.Time) {
	seen := map[[2]uint64]bool{}
	filepath.WalkDir(p, func(_ string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		fi, err := d.Info()
		if err != nil {
			return nil
		}
		n, key, links := sistema.DiskUse(fi)
		if links > 1 && !fi.IsDir() {
			if seen[key] {
				return nil
			}
			seen[key] = true
		}
		size += n
		last = sistema.Newest(last, fi.ModTime())
		return nil
	})
	return
}

func (s *Scanner) measureItem(it *Item, u *sistema.Usage) {
	if it.Run != nil {
		return // ya viene medido
	}
	if !it.Contents {
		it.Size, _ = Measure(it.Path)
		return
	}
	es, _ := os.ReadDir(it.Path)
	for _, e := range es {
		if it.Filter != nil && !it.Filter(e.Name()) {
			continue
		}
		p := filepath.Join(it.Path, e.Name())
		if it.OlderThan > 0 && u.InUse(p, p) != "" {
			continue
		}
		n, last := Measure(p)
		if it.OlderThan > 0 && s.Now.Sub(last) < it.OlderThan {
			continue
		}
		it.children = append(it.children, child{p, n})
		it.Size += n
	}
}
