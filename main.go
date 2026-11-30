package main

import (
	"fmt"
	"log"
	"os"
	"strings"
)

var str = ""

func ReadDirRecursive(s string, count int) []os.DirEntry {
	if s == "" {
		return nil
	}

	d, err := os.ReadDir(s)
	if err != nil {
		log.Fatalln(err)
		return nil
	}
	for _, v := range d {
		if v.IsDir() {
			count += 2
			str += strings.Repeat(".", count) + "/" + ColorString(v.Name(), 4) + "\n"
			ReadDirRecursive(s+v.Name()+"/", count)
		} else {
			str += strings.Repeat(".", count+2) + v.Name() + "\n"
		}
	}
	return d
}
func ColorString(s string, color int) string {
	return string(fmt.Sprintf("\033[%dm%s\033[00m", 30+(color%10), s))
}
func main() {
	if len(os.Args) < 2 {
		fmt.Println("nonono mr fish")
		os.Exit(1)
	}
	if os.Args[1][len(os.Args[1])-1] != '/' {
		os.Args[1] += "/"
	}
	ReadDirRecursive(os.Args[1], 0)
	fmt.Println(str)
}
