# go127-cutlast-example

An example of `strings.CutLast` / `bytes.CutLast`, added in Go 1.27.

While `Cut` splits around the *first* occurrence of the separator, `CutLast`
splits around the *last* one. It turns the manual `strings.LastIndex` +
slicing idiom into a single call.

```sh
go run .
# => CutLast: dir="github.com/mattn" base="go127-cutlast-example" found=true
# => Cut:     head="github.com" rest="mattn/go127-cutlast-example"
```
