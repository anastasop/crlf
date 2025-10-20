# crlf

crlf removes CRLF from text files.

## Usage

`crlf [-w] file.txt`

It writes to standard output the file with the CRLF removed. Use `-w` to overwrite the file in place.

## Install

`go install github.com/anastasop/crlf@latest`

## Bugs

I wrote this to use it on windows from cmd and to be able to install it on multiple machines with `go install`. 

## License

Released under the GPLv3.
