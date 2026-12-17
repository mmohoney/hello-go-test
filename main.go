package main

import (
	"bufio"
	"fmt"
	"os"
	"runtime"
)

func main() {
	fmt.Println("exe ran OK")
	fmt.Println("built with", runtime.Version(), runtime.GOOS+"/"+runtime.GOARCH)
	fmt.Println("press Enter to close")
	bufio.NewReader(os.Stdin).ReadString('\n')
}
