# Art Decoder

## Project overview

Art Decoder is a Go command-line tool that expands run-length encoded text art. Encoded groups use the form `[<count> <text>]`, where the text is repeated the specified number of times. Characters outside groups, including newlines, are preserved.

## Setup and installation

Install Go 1.25 or newer, then run the project from the root directory:

```sh
go run .
```

Be sure to use `go run . -h` to learn how to use the tool in detail.

## Usage guide

Decode a string by passing it as a single argument:

```sh
go run . "[5 #][5 -_]-[5 #]"
```

With no argument, the program reads the complete input from standard input, including multiple lines:

Malformed encoded groups and invalid argument counts produce an error and a non-zero exit status.

```sh
go run . < testdata/cats.encoded.txt
```

Use `-e` to encode text instead:

```sh
go run . -e '######..'
go run . < testdata/kood.encoded.txt | go run . -e
```

## Additional features

- Basic encoder, supporting only runs of single characters, optimised to not give a longer result than the input.
- Standard-input mode supports multi-line art for both decoding and encoding.
- You use standard-input mode by passing no arguments to the command, mirroring the behavior of other bash binaries like `wc`, `cat`, or `fmt`.
