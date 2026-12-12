# square-finder
A square counting tool for 2D arrays (matrix)

Program recognises squares only in straight position (no rotates).

## Usage
```bash
$ ./square-finder < {text file}
```
or
```bash
$ ./square-finder
{your input here}
```
To end your input from keyboard, press Ctrl+D.

### Example of usage
```bash
$ ./square-finder < tests/small_test.txt
15
```
'15' here is how many squares found.

## Build
To build square-finder:
1. Install go compiler.

```bash
# Arch Linux
$ sudo pacman -S --needed go
```

or you can install it [manually](https://go.dev/dl/)

2. Clone the repository.

```bash
$ git clone https://github.com/bakaforlive/square-finder.git
```

3. Build it via `go build .`.

```bash
$ cd square-finder
$ go build .
```

or you can run it immediately without creating executable:
```bash
$ go run .
```

## Source code structure
square-finder/
*    main.go - main function.
*    matrixIO/
     *    matrixIO.go - handles IO with matrix.
*    squareFinder/
     *    squareFinder.go - core logic that counts squares.

## Contributing
PRs are welcome. Fork the repo, create a branch, and submit a pull request.
Reporting a bug via issue are also welcomed.

## Additional details
- This is a straight up task implementation of Day 3 Part 1. Link: https://adventofcode.com/2026/day/3
- The first project where I tried to follow 'Single responsibility' and 'Clean, pure functional core' principles
