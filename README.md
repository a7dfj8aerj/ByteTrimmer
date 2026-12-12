# Byte Trimmer

A portable Windows utility for removing a configurable number of bytes from the beginning of a file or an entire folder of files. The default is **8,390 bytes**. The remaining bytes are copied unchanged, and the output file extension can be set independently. I have used it for deleting headers or prefix on files.

## Download

Get the Windows x64 ZIP from the repository's **Releases** page, extract it, and run `ByteTrimmer.exe`. No installer, Go runtime, or third-party libraries are required. Windows 10 or 11 (64-bit) is recommended. The executable is unsigned; Windows may display a publisher or reputation warning.

## Features

- Adjustable byte count, with a reset button for the 8,390-byte default.
- File and folder selection or drag-and-drop of one file or folder.
- Custom output extension and optional input-extension filter.
- Recursive batch processing with relative folder structure preserved.
- Last confirmed byte count and output extension remembered locally.
- Streaming copy with a 4 MiB buffer, suitable for large files.
- Existing output files are skipped; original files are not modified.
- Progress, skipped-file and error reporting.

## Usage

1. Open the application and choose a file or folder.
2. Enter the desired output extension, with or without the leading dot (e.g. `bin`).
3. Optionally enter an input-extension filter. Leaving it blank processes all regular files.
4. Set **Bytes to remove** to a non-negative whole number, such as `8390` or `4096`. No separators or decimal points. Click **Reset to 8390** to restore the default.
5. Choose an output folder, or leave it blank to use a `trimmed` subfolder inside the selected source folder (or beside a single source file).
6. Enable **Include subfolders** if needed, then click **Start trimming** and confirm.

For example, with 8,390 bytes selected, a 100,000-byte file produces a 91,610-byte file. A zero-byte count copies all bytes unchanged. A file shorter than the selected count is skipped; a file exactly that size produces an empty output. Renaming the extension does not convert the actual file format. This utility is intended for files you are authorized to modify.

The output directory is excluded from the recursive scan when it is inside the source folder. Existing output files and filename collisions are skipped. If different input extensions have the same base name, the first successfully written result wins. Interrupted copies may leave a temporary `.byte-trimmer-*` file. The program does not send files or settings over the network. Settings are stored in the `ByteTrimmer8390` directory under the current user's Windows application data folder.

## Build from source

Install Go 1.20 or newer (a currently supported Go version is recommended). In PowerShell, from the repository directory:

```powershell
go test -v ./...
$env:GOOS = 'windows'
$env:GOARCH = 'amd64'
$env:CGO_ENABLED = '0'
go build -trimpath -ldflags='-s -w -H=windowsgui' -o ByteTrimmer.exe .
```

The GUI uses native Windows APIs. No external Go dependencies are used. The build workflow in `.github/workflows/build.yml` runs automated tests on Windows and uploads a portable build artifact on pushes and pull requests. Public releases can be created separately with the built ZIP.

## Tests

`go test -v ./...` verifies byte accuracy, custom offsets, input validation, zero-byte and exact-length behavior, preservation of original files, overwrite protection, folder processing, filtering, recursion and output-directory exclusion.

## License

MIT. See [LICENSE](LICENSE).
