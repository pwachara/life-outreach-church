package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
)

func main() {
	url := "https://github.com/ganigeorgiev/pocketbase/pocketbase/releases/download/v0.43.3/pocketbase-v0.43.3-source.zip"
	tmpZip := "server/pocketbase.zip"
	dest := "server/pocketbase-src"

	// download
	out, err := os.Create(tmpZip)
	if err != nil {
		fmt.Println("create tmp zip:", err)
		os.Exit(1)
	}
	defer out.Close()
	resp, err := http.Get(url)
	if err != nil {
		fmt.Println("http get:", err)
		os.Exit(1)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		fmt.Println("status:", resp.StatusCode)
		os.Exit(1)
	}
	n, err := io.Copy(out, resp.Body)
	if err != nil {
		fmt.Println("copy:", err)
		os.Exit(1)
	}
	out.Close()
	fmt.Println(n, "bytes downloaded")

	// extract
	if err := os.RemoveAll(dest); err != nil {
		fmt.Println("remove dest:", err)
		os.Exit(1)
	}
	if err := os.MkdirAll(dest, 0755); err != nil {
		fmt.Println("mkdir dest:", err)
		os.Exit(1)
	}
	cmd := exec.Command("unzip", "-o", tmpZip, "-d", dest)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		fmt.Println("unzip failed:", err)
		os.Exit(1)
	}
	if err := os.Remove(tmpZip); err != nil {
		fmt.Println("remove tmp zip:", err)
	}

	// report layout
	fmt.Println("done")
	walkErr := filepath.Walk(dest, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.IsDir() && (filepath.Ext(path) == ".go" || filepath.Base(path) == "go.mod" || filepath.Base(path) == "go.sum") {
			rel, _ := filepath.Rel(dest, path)
			fmt.Println(rel)
		}
		return nil
	})
	if walkErr != nil {
		fmt.Println("walk error:", walkErr)
	}
}
