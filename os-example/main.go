package main

import (
	"fmt"
	"os/exec"

	"bytes"
	"io"

	"golang.org/x/text/encoding/simplifiedchinese"
	"golang.org/x/text/transform"
)

func GbkToUtf8(s []byte) ([]byte, error) {
	reader := transform.NewReader(bytes.NewReader(s), simplifiedchinese.GBK.NewDecoder())
	return io.ReadAll(reader)
}

func main() {
	cmd := exec.Command("cmd", "/C", "dir")
	out, err := cmd.Output()
	if err != nil {
		panic(err)
	}

	utf8Out, err := GbkToUtf8(out)
	if err != nil {
		panic(err)
	}

	fmt.Println(string(utf8Out))
}
