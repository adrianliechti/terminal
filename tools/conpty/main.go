// Command conpty gets the pseudo console that Microsoft publishes for
// terminals to bring along (MIT License). It passes images and other new
// sequences on, which the one of many Windows versions does not.
package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"flag"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
)

const (
	version = "1.24.261001001"
	sum     = "4d6aaddc1d2385c9f5897df28f33879f699f8f2783315d5204cf3d8c3616ac5f"
	url     = "https://api.nuget.org/v3-flatcontainer/microsoft.windows.console.conpty/" + version + "/microsoft.windows.console.conpty." + version + ".nupkg"
)

func main() {
	log.SetFlags(0)
	arch := flag.String("arch", "amd64", "amd64 or arm64")
	out := flag.String("out", ".", "the directory of the application")
	flag.Parse()
	name := map[string]string{"amd64": "x64", "arm64": "arm64"}[*arch]
	if name == "" {
		log.Fatalf("no pseudo console for %s", *arch)
	}
	r, err := http.Get(url)
	if err != nil {
		log.Fatal(err)
	}
	defer r.Body.Close()
	data, err := io.ReadAll(r.Body)
	if err != nil || r.StatusCode != http.StatusOK {
		log.Fatal(r.Status, " ", err)
	}
	if h := sha256.Sum256(data); hex.EncodeToString(h[:]) != sum {
		log.Fatal("the package is not the expected one")
	}
	z, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		log.Fatal(err)
	}
	if err := os.MkdirAll(*out, 0o755); err != nil {
		log.Fatal(err)
	}
	for _, path := range []string{"runtimes/win-" + name + "/native/conpty.dll", "build/native/runtimes/" + name + "/OpenConsole.exe"} {
		f, err := z.Open(path)
		if err != nil {
			log.Fatal(err)
		}
		data, err := io.ReadAll(f)
		if err != nil {
			log.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(*out, filepath.Base(path)), data, 0o755); err != nil {
			log.Fatal(err)
		}
	}
}
