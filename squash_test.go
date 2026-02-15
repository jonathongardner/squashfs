package squashfs

import (
	"testing"
)

func TestSquashFs(t *testing.T) {
	fs, err := OpenSquashfs("testdata/foo.squashfs")
	if err != nil {
		t.Fatalf("Failed to open squashfs file: %v", err)
	}
	defer fs.Close()
}
