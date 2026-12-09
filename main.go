package main

import (
	"fmt"
	"log"
	"os"
	"strings"
)

func ColorString(s string, color int) string {
	return string(fmt.Sprintf("\033[%dm%s\033[00m", 30+(color%10), s))
}

func ReadDirRecursive(str *strings.Builder, s string, count int) []os.DirEntry {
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
			str.WriteString(strings.Repeat(".", count))
			str.WriteString("/")
			str.WriteString(ColorString(v.Name(), 4))
			str.WriteString("\n")
			ReadDirRecursive(str, s+v.Name()+"/", count+2)
		} else {
			str.WriteString(strings.Repeat(".", count+3))
			str.WriteString(v.Name())
			str.WriteString("\n")
		}
	}
	return d
}

func main() {
	var str = strings.Builder{}

	path := ""
	if len(os.Args) > 1 {
		path = os.Args[1] + "/"
	} else {
		path = "./"
	}
	ReadDirRecursive(&str, path, 0)
	fmt.Println(str.String())
}
