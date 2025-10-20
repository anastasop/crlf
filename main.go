package main

import (
	"bufio"
	"flag"
	"fmt"
	"log"
	"os"
)

func usage() {
	fmt.Fprintln(os.Stderr, `usage: crlf [-w] [file]

Crlf removes crlf \r\n from text files.`)
	os.Exit(2)
}

var (
	overwrite = flag.Bool("w", false, "overwrite file")
)

func main() {
	log.SetPrefix("")
	log.SetFlags(0)
	flag.Usage = usage
	flag.Parse()

	var ifname, ofname string
	var err error
	fin := os.Stdin
	fout := os.Stdout

	if flag.NArg() == 0 {
		if *overwrite {
			log.Fatal("can't overwrite stdin")
		}
	} else if flag.NArg() > 1 {
		usage()
	} else {
		ifname = flag.Arg(0)
		fin, err = os.Open(ifname)
		if err != nil {
			log.Fatal(err)
		}
		defer fin.Close()

		if *overwrite {
			ofname = ifname + ".crlf"
			fout, err = os.Create(ofname)
			if err != nil {
				log.Fatal(err)
			}
			defer fout.Close()
		}
	}

	scanner := bufio.NewScanner(fin)
	for scanner.Scan() {
		fout.WriteString(scanner.Text())
		fout.WriteString("\n")
	}
	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	if *overwrite {
		if err := fin.Close(); err != nil {
			log.Fatal(err)
		}
		if err := fout.Close(); err != nil {
			log.Fatal(err)
		}
		if err := os.Rename(ofname, ifname); err != nil {
			log.Fatal(err)
		}
	}
}
