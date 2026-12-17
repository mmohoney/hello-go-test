# hello-go

A tiny Go program. It prints a few lines and waits for Enter. It exists only to check that you can
build a Windows exe from source and that it runs on your machine.

## Build it

1. Install Go from https://go.dev/dl/ (or run `winget install GoLang.Go`), then open a new terminal.
2. Check it works: `go version`
3. Get this folder, either with `git clone` or by downloading the ZIP from the green Code button and
   unzipping it.
4. In that folder run:

```
go build -o hello.exe .
```

No other downloads are needed. The program uses only Go's standard library.

## Run it

```
.\hello.exe
```

You should see:

```
exe ran OK
built with go1.x.y windows/amd64
press Enter to close
```

Press Enter to close it.

## If it doesn't work

- `go` is not recognized: close and reopen the terminal after installing Go.
- Windows or your security software blocks `hello.exe`: that is the thing this test is meant to find out.
  The exe is built on your own machine and is not signed.
