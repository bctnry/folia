# Folia

A web quasi-framework for Go.

Build this by running `go build cmd/main.go`.

``` sh
folia [options] generate-template [source-dir]
folia [options] pack-static [source-dir]
folia [options] embed-static [static-dir] [template-dir]
```

Supported options:

+ `--output, -o OUTPUT_FILE` - specify the output file name.
+ `--package, -p PACKAGE_NAME` - use the specified package name instead of the one inferred from source directory.

