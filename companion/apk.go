package main

import (
	"archive/zip"
	"fmt"
)

// validateAPK rejects metadata responses and damaged downloads before handing
// them to Android. Signature and package compatibility are checked by Android.
func validateAPK(path string) error {
	archive, err := zip.OpenReader(path)
	if err != nil {
		return fmt.Errorf("download is not a valid APK: %w", err)
	}
	defer archive.Close()
	for _, file := range archive.File {
		if file.Name == "AndroidManifest.xml" && file.UncompressedSize64 > 0 {
			return nil
		}
	}
	return fmt.Errorf("download is not a valid APK: AndroidManifest.xml is missing")
}
