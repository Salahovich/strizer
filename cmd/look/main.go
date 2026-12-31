// Look scans a drive and says what is big on it. It is for work on the engine, and changes nothing.
package main

import (
	"cmp"
	"context"
	"fmt"
	"log"
	"os"
	"slices"
	"time"

	"github.com/Salahovich/strizer/internal/disk"
	"github.com/Salahovich/strizer/internal/rules"
	"github.com/Salahovich/strizer/internal/scan"
)

func main() {
	if len(os.Args) != 2 {
		log.Fatal("say which drive or folder, such as C:\\")
	}
	tree, err := scan.Run(context.Background(), os.Args[1], &scan.Progress{})
	if err != nil {
		log.Fatal(err)
	}
	top := tree.Info(0)
	fmt.Printf("%d entries, %d files, %.1f GB on the drive, %.1f GB of data, in %s\n",
		tree.Len(), top.Files, gb(top.Alloc), gb(top.Size), tree.Took.Round(1e6))
	start := time.Now()
	found := rules.Look(tree, disk.Here(), 60)
	fmt.Println("rules took", time.Since(start).Round(1e6))
	for _, f := range found {
		fmt.Printf("  %8.2f GB  %-5s %-7s %s (%d places)\n", gb(f.Size), f.Verdict, f.How, f.Title, len(f.Places))
		for _, place := range f.Places[:min(4, len(f.Places))] {
			fmt.Printf("               %8.2f  %s\n", gb(place.Size), place.Path)
		}
	}
	at := scan.ID(0)
	for range 1 {
		children := tree.Children(at)
		slices.SortFunc(children, func(a, b scan.Info) int { return cmp.Compare(b.Alloc, a.Alloc) })
		fmt.Println(tree.Path(at))
		for _, child := range children[:min(12, len(children))] {
			fmt.Printf("  %8.2f GB  %7d files  %s\n", gb(child.Alloc), child.Files, child.Name)
		}
		if len(children) == 0 || !children[0].IsDir() {
			return
		}
		at = children[0].ID
	}
}

func gb(bytes int64) float64 { return float64(bytes) / (1 << 30) }
