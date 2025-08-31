package main

import (
	"time"
	"fmt"
	"os"
	"os/user"
	"syscall"
	"strconv"

	"github.com/dustin/go-humanize"
)

const (
	RESET = "\033[0m"
	GREEN = "\033[32m"
	CYAN  = "\033[36m"
	BLUE  = "\033[34m"
	ANY_EXECUTABLE = 0111
)

func main() {
	if len(os.Args) <= 1 {
		os.Args = append(os.Args, "./")
	}
	for i, dirname := range os.Args[1:] {
		files, err := os.ReadDir(dirname)
		if err != nil {
			fmt.Println("ls: Occurred an error during reading a directory")
			return
		}

		var totalSize int64
		var data []string
		for _, file := range files {
			fileInfo, err := file.Info()
			if err != nil {
				fmt.Println("ls: Occurred an error during reading a file info")
				return
			}
			stat, ok := fileInfo.Sys().(*syscall.Stat_t)
			if !ok {
				fmt.Println("ls: Occurred an error during reading File Info")
				return
			}
			u, err := user.LookupId(strconv.Itoa(int(stat.Uid)))
			if err != nil {
				fmt.Println("ls: Occurred an error during reading an owner info")
				return
			}
			name := file.Name()
			if fileInfo.IsDir() {
				name = fmt.Sprintf("%s%s%s", BLUE, file.Name(), RESET)
			} else if fileInfo.Mode()&os.ModeSymlink != 0 {
				destination, err := os.Readlink(file.Name())
				if err != nil {
					fmt.Println("ls: Occurred an error during reading an file link destination")
					return
				}
				name = fmt.Sprintf("%s%s%s -> %s", CYAN, file.Name(), RESET, destination)
			} else if fileInfo.Mode()&ANY_EXECUTABLE != 0 {
				name = fmt.Sprintf("%s%s%s", GREEN, file.Name(), RESET)
			}
			modTime := fileInfo.ModTime().Format(time.Stamp)
			size := humanize.Bytes(uint64(fileInfo.Size()))
			totalSize += fileInfo.Size()
			line := fmt.Sprintf("%s %s %6s %s %s\n", fileInfo.Mode(), u.Username, size, modTime, name)
			data = append(data, line)
		}

		if len(os.Args[1:])-1 != 0 {
			fmt.Printf("%s:\n", dirname)
		}
		fmt.Printf("total %s\n", humanize.Bytes(uint64(totalSize)))
		for _, l := range data {
			fmt.Print(l)
		}

		if len(os.Args[1:])-1 != i {
			fmt.Println()
		}
	}
}
